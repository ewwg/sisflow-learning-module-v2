package content

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/sisflow/learning-module/learning/mastery"
)

func catalogConcept(id string) mastery.Concept {
	levels := make([]mastery.EvidenceLevelDefinition, 5)
	for i := range levels {
		levels[i] = mastery.EvidenceLevelDefinition{Level: i + 1, Title: "Level", Description: "Description"}
	}
	return mastery.Concept{ID: id, Title: "Concept", Definition: mastery.ConceptDefinition{
		Version: "1", Description: "Definition",
		Evidence:          []mastery.EvidenceDefinition{{ID: "evidence", Title: "Evidence", Description: "Evidence", Levels: levels, Sufficiency: mastery.SufficiencyPolicy{Window: 2, MinSuccesses: 1}}},
		RequiredEvidence:  []mastery.RequiredEvidence{{EvidenceID: "evidence", RequiredLevel: 1}},
		SuitableMechanics: []string{"single_choice"},
	}}
}

func writeCatalogFile(t *testing.T, dir, name string, concepts []mastery.Concept) {
	t.Helper()
	data, err := json.Marshal(map[string]any{"concepts": concepts})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestLoadMasteryConcepts(t *testing.T) {
	dir := t.TempDir()
	writeCatalogFile(t, dir, "concepts.json", []mastery.Concept{catalogConcept("concept-a")})
	if err := os.WriteFile(filepath.Join(dir, "other.json"), []byte(`{"version":"1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := LoadMasteryConcepts(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got["concept-a"].ID != "concept-a" {
		t.Fatalf("unexpected Concept catalog: %#v", got)
	}
}

func TestLoadMasteryConceptsRejectsDuplicateIDs(t *testing.T) {
	dir := t.TempDir()
	writeCatalogFile(t, dir, "one.json", []mastery.Concept{catalogConcept("concept-a")})
	writeCatalogFile(t, dir, "two.json", []mastery.Concept{catalogConcept("concept-a")})
	if _, err := LoadMasteryConcepts(dir); err == nil {
		t.Fatal("expected duplicate Concept ID to be rejected")
	}
}

func TestValidateLearningBindingsAcceptsMatchingPublishedVariant(t *testing.T) {
	root := t.TempDir()
	contentDir := filepath.Join(root, "content")
	courseDir := filepath.Join(root, "course")
	if err := os.MkdirAll(contentDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(courseDir, 0o700); err != nil {
		t.Fatal(err)
	}
	catalog := `{"concepts":[{"id":"concept-a","definition":{"evidence":[{"id":"evidence-a"}]}}],"variants":[{"id":"variant-a","concept_id":"concept-a","mechanic_id":"single_choice","target_evidence":"evidence-a","target_level":1,"status":"published","payload":{"course_id":"course-a","exercise_id":"exercise-a"}}]}`
	if err := os.WriteFile(filepath.Join(contentDir, "catalog.json"), []byte(catalog), 0o600); err != nil {
		t.Fatal(err)
	}
	course := `{"course":{"id":"course-a"},"exercises":{"exercise-a":{"id":"exercise-a","learning":{"concept_id":"concept-a","evidence_id":"evidence-a","variant_id":"variant-a","target_level":1,"mechanic_id":"single_choice","evaluation_mode":"backend"}}}}`
	coursePath := filepath.Join(courseDir, "default.json")
	if err := os.WriteFile(coursePath, []byte(course), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ValidateLearningBindings(contentDir, coursePath); err != nil {
		t.Fatalf("expected matching binding, got %v", err)
	}
}

func TestValidateLearningBindingsRejectsVariantMismatch(t *testing.T) {
	root := t.TempDir()
	contentDir := filepath.Join(root, "content")
	courseDir := filepath.Join(root, "course")
	if err := os.MkdirAll(contentDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(courseDir, 0o700); err != nil {
		t.Fatal(err)
	}
	catalog := `{"concepts":[{"id":"concept-a","definition":{"evidence":[{"id":"evidence-a"}]}}],"variants":[{"id":"variant-a","concept_id":"concept-a","mechanic_id":"single_choice","target_evidence":"evidence-a","target_level":1,"status":"published","payload":{"course_id":"course-a","exercise_id":"exercise-a"}}]}`
	if err := os.WriteFile(filepath.Join(contentDir, "catalog.json"), []byte(catalog), 0o600); err != nil {
		t.Fatal(err)
	}
	course := `{"course":{"id":"course-a"},"exercises":{"exercise-a":{"id":"exercise-a","learning":{"concept_id":"concept-a","evidence_id":"evidence-a","variant_id":"variant-a","target_level":2,"mechanic_id":"single_choice","evaluation_mode":"backend"}}}}`
	coursePath := filepath.Join(courseDir, "default.json")
	if err := os.WriteFile(coursePath, []byte(course), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ValidateLearningBindings(contentDir, coursePath); err == nil {
		t.Fatal("expected mismatched target level to be rejected")
	}
}
