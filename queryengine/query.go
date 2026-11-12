package queryengine

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

type Query struct {
	All []Condition `json:"all,omitempty"`
	Any []Condition `json:"any,omitempty"`
}

type Condition struct {
	Path  string `json:"path"`
	Op    string `json:"op"`
	Value any    `json:"value,omitempty"`
}

type Builder struct{}

func New() *Builder {
	return &Builder{}
}

// Build превращает Query в:
//
//   jsonb_path_exists(analysis, $1::jsonpath, $2::jsonb)
//   AND jsonb_path_exists(analysis, $3::jsonpath, $4::jsonb)
//
// Аргументы возвращаются отдельно и готовы для database/sql / pgx.
func (b *Builder) Build(q Query) (string, []any, error) {
	if len(q.All) == 0 && len(q.Any) == 0 {
		return "", nil, fmt.Errorf("query is empty")
	}

	var parts []string
	var args []any
	nextArg := 1

	if len(q.All) > 0 {
		allSQL, allArgs, err := b.buildGroup(q.All, "AND", &nextArg)
		if err != nil {
			return "", nil, err
		}

		parts = append(parts, allSQL)
		args = append(args, allArgs...)
	}

	if len(q.Any) > 0 {
		anySQL, anyArgs, err := b.buildGroup(q.Any, "OR", &nextArg)
		if err != nil {
			return "", nil, err
		}

		parts = append(parts, anySQL)
		args = append(args, anyArgs...)
	}

	return strings.Join(parts, " AND "), args, nil
}

func (b *Builder) buildGroup(
	conditions []Condition,
	operator string,
	nextArg *int,
) (string, []any, error) {
	if len(conditions) == 0 {
		return "", nil, fmt.Errorf("empty condition group")
	}

	var parts []string
	var args []any

	for _, condition := range conditions {
		sql, conditionArgs, err := b.buildCondition(condition, nextArg)
		if err != nil {
			return "", nil, err
		}

		parts = append(parts, sql)
		args = append(args, conditionArgs...)
	}

	if len(parts) == 1 {
		return parts[0], args, nil
	}

	return "(" + strings.Join(parts, " "+operator+" ") + ")", args, nil
}

func (b *Builder) buildCondition(
	c Condition,
	nextArg *int,
) (string, []any, error) {
	path, err := normalizePath(c.Path)
	if err != nil {
		return "", nil, err
	}

	switch c.Op {
	case "exists":
		jsonPath := buildExistsJSONPath(path)

		pathPlaceholder := fmt.Sprintf("$%d::jsonpath", *nextArg)
		*nextArg++

		return fmt.Sprintf(
			"jsonb_path_exists(analysis, %s)",
			pathPlaceholder,
		), []any{jsonPath}, nil

	case "eq", "contains", "neq":
		jsonPath, err := buildValueJSONPath(path, c.Op)
		if err != nil {
			return "", nil, err
		}

		pathPlaceholder := fmt.Sprintf("$%d::jsonpath", *nextArg)
		*nextArg++

		varsPlaceholder := fmt.Sprintf("$%d::jsonb", *nextArg)
		*nextArg++

		vars, err := json.Marshal(map[string]any{
			"value": c.Value,
		})
		if err != nil {
			return "", nil, fmt.Errorf(
				"marshal condition value: %w",
				err,
			)
		}

		expression := fmt.Sprintf(
			"jsonb_path_exists(analysis, %s, %s)",
			pathPlaceholder,
			varsPlaceholder,
		)

		return expression, []any{
			jsonPath,
			string(vars),
		}, nil

	default:
		return "", nil, fmt.Errorf(
			"unsupported operation %q",
			c.Op,
		)
	}
}

var validSegment = regexp.MustCompile(
	`^[A-Za-z_][A-Za-z0-9_]*$`,
)

func normalizePath(path string) ([]string, error) {
	path = strings.TrimSpace(path)

	if path == "" {
		return nil, fmt.Errorf("path is empty")
	}

	raw := strings.Split(path, ".")
	result := make([]string, 0, len(raw))

	for _, segment := range raw {
		if segment == "" {
			return nil, fmt.Errorf(
				"invalid path %q: empty segment",
				path,
			)
		}

		array := strings.HasSuffix(segment, "[]")

		name := strings.TrimSuffix(segment, "[]")

		if !validSegment.MatchString(name) {
			return nil, fmt.Errorf(
				"invalid path segment %q",
				segment,
			)
		}

		if array {
			result = append(result, name+"[]")
		} else {
			result = append(result, name)
		}
	}

	return result, nil
}

func buildExistsJSONPath(segments []string) string {
	var b strings.Builder

	b.WriteString("$")

	for _, segment := range segments {
		if strings.HasSuffix(segment, "[]") {
			name := strings.TrimSuffix(segment, "[]")
			b.WriteString(".")
			b.WriteString(name)
			b.WriteString("[*]")
		} else {
			b.WriteString(".")
			b.WriteString(segment)
		}
	}

	return b.String()
}

func buildValueJSONPath(
	segments []string,
	op string,
) (string, error) {
	if len(segments) == 0 {
		return "", fmt.Errorf("empty path")
	}

	// Последний сегмент [] означает:
	//
	// gender_coding.build_coding[]
	//
	// => $.gender_coding.build_coding[*] ? (@ == $value)
	//
	last := segments[len(segments)-1]
	lastIsArray := strings.HasSuffix(last, "[]")

	// Внутренний [] означает:
	//
	// subjects[].garment.identification.type
	//
	// => $.subjects[*] ? (@.garment.identification.type == $value)
	//
	arrayIndex := -1

	for i, segment := range segments[:len(segments)-1] {
		if strings.HasSuffix(segment, "[]") {
			arrayIndex = i
			break
		}
	}

	var b strings.Builder

	b.WriteString("$")

	switch {
	case arrayIndex >= 0:
		// Например:
		// subjects[].garment.identification.type

		for i := 0; i < arrayIndex; i++ {
			b.WriteString(".")
			b.WriteString(segments[i])
		}

		b.WriteString(".")
		b.WriteString(strings.TrimSuffix(
			segments[arrayIndex],
			"[]",
		))
		b.WriteString("[*]")

		b.WriteString(" ? (@")

		for _, segment := range segments[arrayIndex+1:] {
			b.WriteString(".")
			b.WriteString(strings.TrimSuffix(segment, "[]"))

			if strings.HasSuffix(segment, "[]") {
				b.WriteString("[*]")
			}
		}

		switch op {
		case "eq", "contains":
			b.WriteString(" == $value")
		case "neq":
			b.WriteString(" != $value")
		}

		b.WriteString(")")

	case lastIsArray:
		// Например:
		// gender_coding.build_coding[]

		for _, segment := range segments[:len(segments)-1] {
			b.WriteString(".")
			b.WriteString(segment)
		}

		b.WriteString(".")
		b.WriteString(strings.TrimSuffix(last, "[]"))
		b.WriteString("[*]")

		switch op {
		case "eq", "contains":
			b.WriteString(" ? (@ == $value)")
		case "neq":
			b.WriteString(" ? (@ != $value)")
		}

	default:
		// Обычный scalar:
		//
		// occasion_context.season
		//
		for _, segment := range segments {
			b.WriteString(".")
			b.WriteString(segment)
		}

		switch op {
		case "eq", "contains":
			b.WriteString(" ? (@ == $value)")
		case "neq":
			b.WriteString(" ? (@ != $value)")
		}
	}

	return b.String(), nil
}