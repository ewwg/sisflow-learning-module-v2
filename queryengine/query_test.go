package queryengine

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestFemaleAndShorts(t *testing.T) {
	q := Query{
		All: []Condition{
			{
				Path:  "subjects[].visual_gender_presentation",
				Op:    "eq",
				Value: "female",
			},
			{
				Path:  "subjects[].garment.identification.type",
				Op:    "eq",
				Value: "shorts",
			},
		},
	}

	sql, args, err := New().Build(q)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(sql, "jsonb_path_exists") {
		t.Fatalf("expected jsonb_path_exists, got:\n%s", sql)
	}

	if len(args) != 4 {
		t.Fatalf("expected 4 args, got %d", len(args))
	}

	if args[0] != "$.subjects[*] ? (@.visual_gender_presentation == $value)" {
		t.Fatalf("unexpected first JSONPath: %v", args[0])
	}

	if args[2] != "$.subjects[*] ? (@.garment.identification.type == $value)" {
		t.Fatalf("unexpected second JSONPath: %v", args[2])
	}
}

func TestSummer(t *testing.T) {
	q := Query{
		All: []Condition{
			{
				Path:  "occasion_context.season",
				Op:    "eq",
				Value: "summer",
			},
		},
	}

	sql, args, err := New().Build(q)
	if err != nil {
		t.Fatal(err)
	}

	if len(args) != 2 {
		t.Fatalf("expected 2 args, got %d", len(args))
	}

	if args[0] != "$.occasion_context.season ? (@ == $value)" {
		t.Fatalf("unexpected JSONPath: %v", args[0])
	}

	if !strings.Contains(sql, "jsonb_path_exists") {
		t.Fatalf("expected jsonb_path_exists, got:\n%s", sql)
	}
}

func TestAthletic(t *testing.T) {
	q := Query{
		All: []Condition{
			{
				Path:  "gender_coding.build_coding[]",
				Op:    "eq",
				Value: "athletic",
			},
		},
	}

	_, args, err := New().Build(q)
	if err != nil {
		t.Fatal(err)
	}

	if len(args) != 2 {
		t.Fatalf("expected 2 args, got %d", len(args))
	}

	if args[0] != "$.gender_coding.build_coding[*] ? (@ == $value)" {
		t.Fatalf("unexpected JSONPath: %v", args[0])
	}
}

func TestAny(t *testing.T) {
	q := Query{
		Any: []Condition{
			{
				Path:  "occasion_context.season",
				Op:    "eq",
				Value: "summer",
			},
			{
				Path:  "occasion_context.season",
				Op:    "eq",
				Value: "spring",
			},
		},
	}

	sql, args, err := New().Build(q)
	if err != nil {
		t.Fatal(err)
	}

	if len(args) != 4 {
		t.Fatalf("expected 4 args, got %d", len(args))
	}

	if !strings.Contains(sql, " OR ") {
		t.Fatalf("expected OR, got:\n%s", sql)
	}
}

func TestAllAndAny(t *testing.T) {
	q := Query{
		All: []Condition{
			{
				Path:  "occasion_context.season",
				Op:    "eq",
				Value: "summer",
			},
		},
		Any: []Condition{
			{
				Path:  "gender_coding.build_coding[]",
				Op:    "eq",
				Value: "athletic",
			},
			{
				Path:  "gender_coding.build_coding[]",
				Op:    "eq",
				Value: "classic",
			},
		},
	}

	sql, args, err := New().Build(q)
	if err != nil {
		t.Fatal(err)
	}

	if len(args) != 6 {
		t.Fatalf("expected 6 args, got %d", len(args))
	}

	if !strings.Contains(sql, " AND ") {
		t.Fatalf("expected AND, got:\n%s", sql)
	}

	if !strings.Contains(sql, " OR ") {
		t.Fatalf("expected OR, got:\n%s", sql)
	}
}

func TestExists(t *testing.T) {
	q := Query{
		All: []Condition{
			{
				Path: "subjects[].garment.identification.type",
				Op:   "exists",
			},
		},
	}

	sql, args, err := New().Build(q)
	if err != nil {
		t.Fatal(err)
	}

	if len(args) != 1 {
		t.Fatalf("expected 1 arg, got %d", len(args))
	}

	if args[0] != "$.subjects[*].garment.identification.type" {
		t.Fatalf("unexpected JSONPath: %v", args[0])
	}

	if !strings.Contains(sql, "jsonb_path_exists") {
		t.Fatalf("expected jsonb_path_exists, got:\n%s", sql)
	}
}

func TestInvalidPath(t *testing.T) {
	q := Query{
		All: []Condition{
			{
				Path:  "subjects[].bad-field",
				Op:    "eq",
				Value: "x",
			},
		},
	}

	_, _, err := New().Build(q)

	if err == nil {
		t.Fatal("expected invalid path error")
	}
}

func TestUnsupportedOperation(t *testing.T) {
	q := Query{
		All: []Condition{
			{
				Path:  "occasion_context.season",
				Op:    "between",
				Value: "summer",
			},
		},
	}

	_, _, err := New().Build(q)

	if err == nil {
		t.Fatal("expected unsupported operation error")
	}
}


func TestPostgreSQLFindPhotosByPayload(t *testing.T) {
	dsn := os.Getenv("SISFLOW_DATABASE_URL")

	if dsn == "" {
		t.Skip("SISFLOW_DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	db := NewPostgreSQL(pool)

	payload := []byte(`{
		"photo_query": {
			"all": [
				{
					"path": "subjects[].visual_gender_presentation",
					"op": "eq",
					"value": "female"
				},
				{
					"path": "subjects[].garment.identification.type",
					"op": "eq",
					"value": "shorts"
				}
			]
		}
	}
`)

	photos, err := db.FindPhotosByPayload(
		ctx,
		payload,
		50,
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(photos) != 13 {
		t.Fatalf(
			"expected 13 photos, got %d",
			len(photos),
		)
	}

	expectedCodes := []string{
		"023",
		"049",
		"060",
		"070",
		"072",
		"084",
		"109",
		"110",
		"112",
		"113",
		"195",
		"200",
		"286",
	}

	for i, photo := range photos {
		if photo.Code != expectedCodes[i] {
			t.Fatalf(
				"photo %d: expected code %s, got %s",
				i,
				expectedCodes[i],
				photo.Code,
			)
		}
	}
}



func TestParsePhotoQuery(t *testing.T) {
	payload := []byte(`{
		"photo_query": {
			"all": [
				{
					"path": "subjects[].visual_gender_presentation",
					"op": "eq",
					"value": "female"
				},
				{
					"path": "subjects[].garment.identification.type",
					"op": "eq",
					"value": "shorts"
				}
			]
		}
	}`)

	query, err := ParsePhotoQuery(payload)
	if err != nil {
		t.Fatal(err)
	}

	if len(query.All) != 2 {
		t.Fatalf("expected 2 conditions, got %d", len(query.All))
	}

	if query.All[0].Path != "subjects[].visual_gender_presentation" {
		t.Fatalf("unexpected first path: %s", query.All[0].Path)
	}

	if query.All[1].Path != "subjects[].garment.identification.type" {
		t.Fatalf("unexpected second path: %s", query.All[1].Path)
	}
}