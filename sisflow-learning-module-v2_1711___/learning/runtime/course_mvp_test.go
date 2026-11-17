package runtime

import (
	"os"
	"testing"
)

func TestSkirtSilhouetteMVPCourseValid(t *testing.T) {
	bundle, err := LoadCourseBundle("../courses/skirt-silhouette-mvp/config/default.json")
	if err != nil {
		t.Fatalf("load MVP course: %v", err)
	}

	registryData, err := os.ReadFile("../registry.json")
	if err != nil {
		t.Fatalf("read registry: %v", err)
	}

	registry, err := LoadRegistry(registryData)
	if err != nil {
		t.Fatalf("load registry: %v", err)
	}

	if err := ValidateCourseBundle(bundle, registry); err != nil {
		t.Fatalf("validate MVP course: %v", err)
	}
}
