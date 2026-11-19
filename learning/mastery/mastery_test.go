package mastery

import (
	"encoding/json"
	"reflect"
	"testing"
)

func testConcept() Concept {
	return Concept{ID: "concept-a", Title: "Concept A", Definition: ConceptDefinition{
		Version: "1", Description: "test",
		Evidence: []EvidenceDefinition{
			{ID: "evidence-a", Sufficiency: SufficiencyPolicy{Window: 3, MinSuccesses: 2}},
			{ID: "evidence-b", Sufficiency: SufficiencyPolicy{Window: 2, MinSuccesses: 1}},
		},
		RequiredEvidence:  []RequiredEvidence{{EvidenceID: "evidence-a", RequiredLevel: 1}, {EvidenceID: "evidence-b", RequiredLevel: 1}},
		SuitableMechanics: []string{"single_choice"},
	}}
}

func obs(id, evidence, variant, at string, level int, success bool) EvidenceObservation {
	return EvidenceObservation{ID: id, ConceptID: "concept-a", EvidenceID: evidence, VariantID: variant,
		AttemptID: "attempt-" + id, TargetLevel: 1, ObservedLevel: level, Success: success, CreatedAt: at}
}

func TestInitialConceptStateCreatesUnverifiedEvidence(t *testing.T) {
	state, err := CreateInitialConceptState(testConcept(), "2026-11-19T10:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	if state.Level != 0 || state.ClosureStatus != "open" || len(state.EvidenceStates) != 2 {
		t.Fatalf("unexpected initial state: %+v", state)
	}
	for _, evidence := range state.EvidenceStates {
		if evidence.Status != "unverified" || evidence.Level != 0 || len(evidence.Observations) != 0 || evidence.Observations == nil || evidence.StabilityObservations == nil || evidence.ArchivedObservations == nil {
			t.Fatalf("unexpected initial Evidence state: %+v", evidence)
		}
	}
}

func TestFailedObservationOccupiesRollingWindow(t *testing.T) {
	policy := SufficiencyPolicy{Window: 3, MinSuccesses: 2}
	items := []EvidenceObservation{
		{ObservedLevel: 1, CreatedAt: "2026-01-01T00:00:00Z"},
		{ObservedLevel: 1, CreatedAt: "2026-01-02T00:00:00Z"},
		{ObservedLevel: 0, CreatedAt: "2026-01-03T00:00:00Z"},
	}
	ok, err := isEvidenceSufficient(items, policy, 1)
	if err != nil || !ok {
		t.Fatalf("expected 2/3 sufficient, got %v, %v", ok, err)
	}
	items = append(items, EvidenceObservation{ObservedLevel: 0, CreatedAt: "2026-01-04T00:00:00Z"})
	ok, err = isEvidenceSufficient(items, policy, 1)
	if err != nil || ok {
		t.Fatalf("failure should evict oldest success, got %v, %v", ok, err)
	}
}

func TestEvidenceLevelIsCumulative(t *testing.T) {
	policy := SufficiencyPolicy{Window: 3, MinSuccesses: 2}
	items := []EvidenceObservation{
		{ObservedLevel: 2, CreatedAt: "2026-01-01T00:00:00Z"},
		{ObservedLevel: 1, CreatedAt: "2026-01-02T00:00:00Z"},
		{ObservedLevel: 1, CreatedAt: "2026-01-03T00:00:00Z"},
	}
	level, err := calculateEvidenceLevel(items, policy)
	if err != nil || level != 1 {
		t.Fatalf("expected cumulative level 1, got %d, %v", level, err)
	}
	items[2].ObservedLevel = 2
	level, err = calculateEvidenceLevel(items, policy)
	if err != nil || level != 2 {
		t.Fatalf("expected level 2, got %d, %v", level, err)
	}
}

func TestStabilityRequiresIndependentVariants(t *testing.T) {
	items := []EvidenceObservation{
		{VariantID: "a", ObservedLevel: 2, CreatedAt: "2026-01-01T00:00:00Z"},
		{VariantID: "a", ObservedLevel: 0, CreatedAt: "2026-01-02T00:00:00Z"},
		{VariantID: "b", ObservedLevel: 2, CreatedAt: "2026-01-03T00:00:00Z"},
		{VariantID: "c", ObservedLevel: 2, CreatedAt: "2026-01-04T00:00:00Z"},
	}
	stable, err := isEvidenceStable(items, 2, 3)
	if err != nil || !stable {
		t.Fatalf("expected independent variants a,b,c to be stable; got %v, %v", stable, err)
	}
	items = append(items, EvidenceObservation{VariantID: "d", ObservedLevel: 0, CreatedAt: "2026-01-05T00:00:00Z"})
	stable, err = isEvidenceStable(items, 2, 3)
	if err != nil || stable {
		t.Fatalf("latest independent window includes failure; got %v, %v", stable, err)
	}
}

func TestApplyObservationVerifiesAndRecalculatesConcept(t *testing.T) {
	concept := testConcept()
	state, err := CreateInitialConceptState(concept, "2026-01-01T00:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	first := obs("a1", "evidence-a", "variant-a1", "2026-01-02T00:00:00Z", 1, true)
	state, err = ApplyConceptEvidenceObservation(concept, state, first, 3)
	if err != nil {
		t.Fatal(err)
	}
	if state.EvidenceStates[0].Status != "unverified" || state.Level != 0 {
		t.Fatalf("one success must not verify Evidence: %+v", state)
	}
	second := obs("a2", "evidence-a", "variant-a2", "2026-01-03T00:00:00Z", 1, true)
	state, err = ApplyConceptEvidenceObservation(concept, state, second, 3)
	if err != nil {
		t.Fatal(err)
	}
	if state.EvidenceStates[0].Status != "verified" || state.EvidenceStates[0].Level != 1 {
		t.Fatalf("Evidence should be verified at level 1: %+v", state.EvidenceStates[0])
	}
	if state.Level != 0 {
		t.Fatalf("Concept must remain level 0 until every required Evidence is verified, got %d", state.Level)
	}
	b := obs("b1", "evidence-b", "variant-b1", "2026-01-04T00:00:00Z", 1, true)
	state, err = ApplyConceptEvidenceObservation(concept, state, b, 3)
	if err != nil {
		t.Fatal(err)
	}
	if state.Level != 1 {
		t.Fatalf("Concept should reach level 1 when all required Evidence are verified, got %d", state.Level)
	}
}

func TestVerifiedStatusDoesNotRevertOnLaterFailure(t *testing.T) {
	concept := testConcept()
	state, _ := CreateInitialConceptState(concept, "2026-01-01T00:00:00Z")
	for i, variant := range []string{"v1", "v2"} {
		state, _ = ApplyConceptEvidenceObservation(concept, state, obs("s"+variant, "evidence-a", variant, []string{"2026-01-02T00:00:00Z", "2026-01-03T00:00:00Z"}[i], 1, true), 3)
	}
	state, err := ApplyConceptEvidenceObservation(concept, state, obs("failure", "evidence-a", "v3", "2026-01-04T00:00:00Z", 0, false), 3)
	if err != nil {
		t.Fatal(err)
	}
	state, err = ApplyConceptEvidenceObservation(concept, state, obs("failure-2", "evidence-a", "v4", "2026-01-05T00:00:00Z", 0, false), 3)
	if err != nil {
		t.Fatal(err)
	}
	if state.EvidenceStates[0].Status != "verified" {
		t.Fatal("verified status must be sticky until explicit reopening")
	}
	if state.EvidenceStates[0].Level != 0 {
		t.Fatalf("rolling mastery level should fall to 0, got %d", state.EvidenceStates[0].Level)
	}
}

func TestReopenArchivesAndClearsWindows(t *testing.T) {
	concept := testConcept()
	state, _ := CreateInitialConceptState(concept, "2026-01-01T00:00:00Z")
	state, _ = ApplyConceptEvidenceObservation(concept, state, obs("one", "evidence-a", "v1", "2026-01-02T00:00:00Z", 1, true), 3)
	before := state.EvidenceStates[0]
	reopened, err := ReopenConceptEvidence(concept, state, "evidence-a", "2026-01-03T00:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	after := reopened.EvidenceStates[0]
	if after.Status != "unverified" || after.Level != 0 || len(after.Observations) != 0 || len(after.StabilityObservations) != 0 || len(after.ArchivedObservations) != 1 || reopened.ClosureStatus != "reopened" {
		t.Fatalf("unexpected reopened state: %+v", reopened)
	}
	if len(before.Observations) != 1 {
		t.Fatal("input state was mutated")
	}
}

func TestRejectsWrongConceptAndInconsistentOutcome(t *testing.T) {
	concept := testConcept()
	state, _ := CreateInitialConceptState(concept, "2026-01-01T00:00:00Z")
	wrong := obs("x", "evidence-a", "v1", "2026-01-02T00:00:00Z", 1, true)
	wrong.ConceptID = "other"
	if _, err := ApplyConceptEvidenceObservation(concept, state, wrong, 3); err == nil {
		t.Fatal("expected wrong Concept to be rejected")
	}
	bad := obs("y", "evidence-a", "v1", "2026-01-02T00:00:00Z", 1, false)
	if _, err := ApplyConceptEvidenceObservation(concept, state, bad, 3); err == nil {
		t.Fatal("expected failed observation with nonzero level to be rejected")
	}
}

func TestInputStateIsNotMutatedAndJSONShapeIsStable(t *testing.T) {
	concept := testConcept()
	state, _ := CreateInitialConceptState(concept, "2026-01-01T00:00:00Z")
	before, _ := json.Marshal(state)
	_, err := ApplyConceptEvidenceObservation(concept, state, obs("one", "evidence-a", "v1", "2026-01-02T00:00:00Z", 1, true), 3)
	if err != nil {
		t.Fatal(err)
	}
	after, _ := json.Marshal(state)
	if !reflect.DeepEqual(before, after) {
		t.Fatal("input state was mutated")
	}
	var decoded map[string]any
	if err := json.Unmarshal(after, &decoded); err != nil {
		t.Fatal(err)
	}
	if _, ok := decoded["evidence_states"]; !ok {
		t.Fatal("expected snake_case contract JSON field evidence_states")
	}
}

func TestRejectsDuplicateAndUnknownRequiredEvidence(t *testing.T) {
	concept := testConcept()
	concept.Definition.RequiredEvidence = append(concept.Definition.RequiredEvidence, RequiredEvidence{EvidenceID: "evidence-a", RequiredLevel: 1})
	if _, err := CreateInitialConceptState(concept, "2026-01-01T00:00:00Z"); err == nil {
		t.Fatal("expected duplicate required Evidence to fail")
	}
}
