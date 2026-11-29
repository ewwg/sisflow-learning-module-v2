package contentproduction

import (
	"fmt"
	"sort"
	"github.com/sisflow/learning-module/learning/coursegraph"
)

// QualityReport is a deterministic summary of the production gates.
type QualityReport struct {
	CourseID string         `json:"course_id"`
	Version  string         `json:"version"`
	Status   string         `json:"status"`
	Errors   []string       `json:"errors"`
	Warnings []string       `json:"warnings"`
	Counts   map[string]int `json:"counts"`
}

// CheckQuality runs source-level CPS checks and, when supplied, runtime-bundle checks.
func CheckQuality(s Spec, bundle *RuntimeBundle) QualityReport {
	r := QualityReport{CourseID: s.Course.ID, Version: s.Course.Version, Counts: map[string]int{
		"sections": len(s.LearningMap.Sections), "skills": 0, "contexts": len(s.Contexts), "lessons": len(s.Lessons), "materials": 0, "exercises": len(s.ExerciseBank), "media_assignments": len(s.MediaAssignments), "units": len(s.Assembly.UnitGraph),
	}}
	r.Errors = append(r.Errors, s.Validate()...)
	for _, section := range s.LearningMap.Sections {
		r.Counts["skills"] += len(section.Skills)
	}
	for _, lesson := range s.Lessons {
		r.Counts["materials"] += len(lesson.Materials)
	}
	if bundle != nil {
		r.Errors = append(r.Errors, ValidateRuntimeBundle(*bundle)...)
	}
	sort.Strings(r.Errors)
	if len(r.Errors) > 0 {
		r.Status = "failed"
	} else {
		r.Status = "passed"
	}
	return r
}

// ValidateRuntimeBundle checks referential integrity after compilation, not just source validity.
func ValidateRuntimeBundle(b RuntimeBundle) []string {
	var errs []string
	if b.Course.ID == "" || b.Course.Version == "" || b.Course.Entry == "" {
		errs = append(errs, "runtime.course: id, version and entry are required")
	}
	unitIDs := map[string]RuntimeUnit{}
	for i, u := range b.Course.Units {
		if u.ID == "" {
			errs = append(errs, fmt.Sprintf("runtime.course.units[%d]: id required", i))
			continue
		}
		if _, ok := unitIDs[u.ID]; ok {
			errs = append(errs, "runtime: duplicate unit "+u.ID)
		}
		unitIDs[u.ID] = u
	}
	if _, ok := unitIDs[b.Course.Entry]; !ok {
		errs = append(errs, "runtime.course.entry: unresolved unit "+b.Course.Entry)
	}
	if graph := b.Course.TransitionGraph; graph != nil {
		for _, graphErr := range graph.Validate() {
			errs = append(errs, "runtime.course.transition_graph."+graphErr)
		}
		graphUnits := map[string]bool{}
		entryUnit := ""
		for _, node := range graph.Nodes {
			if node.Kind != coursegraph.NodeKindUnit {
				continue
			}
			if _, ok := unitIDs[node.UnitRef]; !ok {
				errs = append(errs, fmt.Sprintf("runtime transition node %s: unit %s missing", node.ID, node.UnitRef))
			}
			graphUnits[node.UnitRef] = true
			if node.ID == graph.Entry {
				entryUnit = node.UnitRef
			}
		}
		if entryUnit != b.Course.Entry {
			errs = append(errs, "runtime.course.transition_graph.entry must reference course.entry")
		}
		for id := range unitIDs {
			if !graphUnits[id] {
				errs = append(errs, "runtime.course.transition_graph missing unit node for "+id)
			}
		}
	}
	for _, u := range b.Course.Units {
		if _, ok := b.Screens[u.Screen]; !ok {
			errs = append(errs, fmt.Sprintf("runtime unit %s: missing screen %s", u.ID, u.Screen))
		}
		if _, ok := b.Contents[u.Content]; !ok {
			errs = append(errs, fmt.Sprintf("runtime unit %s: missing content %s", u.ID, u.Content))
		}
		if u.Exercise != nil {
			if _, ok := b.Exercises[*u.Exercise]; !ok {
				errs = append(errs, fmt.Sprintf("runtime unit %s: missing exercise %s", u.ID, *u.Exercise))
			}
		}
		for name, target := range map[string]*string{"next": u.Next, "onCorrect": u.OnCorrect, "onWrong": u.OnWrong} {
			if target != nil {
				if _, ok := unitIDs[*target]; !ok {
					errs = append(errs, fmt.Sprintf("runtime unit %s: %s target %s missing", u.ID, name, *target))
				}
			}
		}
	}
	// Every generated media reference must resolve to a declared photo slot.
	for id, c := range b.Contents {
		inspectPhotoRefs(c.Data, "content "+id, b.PhotoSlots, &errs)
	}
	return errs
}
func inspectPhotoRefs(v any, path string, slots map[string]RuntimePhotoSlot, errs *[]string) {
	switch x := v.(type) {
	case string:
		if len(x) > 1 && x[0] == '@' {
			if _, ok := slots[x[1:]]; !ok {
				*errs = append(*errs, fmt.Sprintf("%s: unresolved photo slot %s", path, x))
			}
		}
	case []any:
		for i, z := range x {
			inspectPhotoRefs(z, fmt.Sprintf("%s[%d]", path, i), slots, errs)
		}
	case []string:
		for i, z := range x {
			inspectPhotoRefs(z, fmt.Sprintf("%s[%d]", path, i), slots, errs)
		}
	case map[string]any:
		for k, z := range x {
			inspectPhotoRefs(z, path+"."+k, slots, errs)
		}
	}
}
