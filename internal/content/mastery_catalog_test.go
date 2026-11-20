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
