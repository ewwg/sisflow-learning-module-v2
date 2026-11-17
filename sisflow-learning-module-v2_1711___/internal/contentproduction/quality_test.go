package contentproduction

import (
	"encoding/json"
	"testing"
)

func TestRuntimeBundleRejectsMissingReferences(t *testing.T) {
	b := RuntimeBundle{Course: RuntimeCourse{ID: "c", Version: "1", Entry: "u", Units: []RuntimeUnit{{ID: "u", Screen: "missing", Content: "missing", Next: ptr("absent")}}}, Screens: map[string]json.RawMessage{}, Contents: map[string]RuntimeContent{}, Exercises: map[string]RuntimeExercise{}, PhotoSlots: map[string]RuntimePhotoSlot{}}
	if len(ValidateRuntimeBundle(b)) < 3 {
		t.Fatal("expected missing screen/content/navigation errors")
	}
}
func TestRuntimeBundleAcceptsValidReferences(t *testing.T) {
	b := RuntimeBundle{Course: RuntimeCourse{ID: "c", Version: "1", Entry: "u", Units: []RuntimeUnit{{ID: "u", Screen: "scr", Content: "c-u"}}}, Screens: map[string]json.RawMessage{"scr": {}}, Contents: map[string]RuntimeContent{"c-u": {ID: "c-u", Data: map[string]any{}}}}
	if errs := ValidateRuntimeBundle(b); len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}
