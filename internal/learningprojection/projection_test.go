package learningprojection

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/sisflow/learning-module/internal/learningstore"
	"github.com/sisflow/learning-module/learning/mastery"
)

type memoryProjectionRepository struct {
	records []learningstore.HistoryRecord
	state   json.RawMessage
	updated time.Time
	calls   int
}

func (r *memoryProjectionRepository) ProjectConceptState(
	_ context.Context,
	_ string,
	_ string,
	project func([]learningstore.HistoryRecord) (json.RawMessage, time.Time, error),
) error {
	r.calls++
	state, updatedAt, err := project(r.records)
	if err != nil {
		return err
	}
	r.state = append(json.RawMessage(nil), state...)
	r.updated = updatedAt
	return nil
}

func projectionConcept() mastery.Concept {
	levels := make([]mastery.EvidenceLevelDefinition, 5)
	for i := range levels {
		levels[i] = mastery.EvidenceLevelDefinition{Level: i + 1, Title: "Level", Description: "Description"}
	}
	return mastery.Concept{ID: "concept-a", Title: "Concept A", Definition: mastery.ConceptDefinition{
		Version: "1", Description: "Definition",
		Evidence:          []mastery.EvidenceDefinition{{ID: "evidence-a", Title: "Evidence A", Description: "Evidence", Levels: levels, Sufficiency: mastery.SufficiencyPolicy{Window: 2, MinSuccesses: 1}}},
		RequiredEvidence:  []mastery.RequiredEvidence{{EvidenceID: "evidence-a", RequiredLevel: 1}},
		SuitableMechanics: []string{"single_choice"},
	}}
}

func TestRebuildConceptStateFromHistoryPersistsDeterministicSnapshot(t *testing.T) {
	at := time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)
	observation := mastery.EvidenceObservation{
		ID: "observation-1", ConceptID: "concept-a", EvidenceID: "evidence-a", VariantID: "variant-a",
		AttemptID: "attempt-1", TargetLevel: 1, ObservedLevel: 1, Success: true,
		CreatedAt: at.Format(time.RFC3339Nano),
	}
	payload, err := json.Marshal(map[string]any{"observation": observation})
	if err != nil {
		t.Fatal(err)
	}
	repo := &memoryProjectionRepository{records: []learningstore.HistoryRecord{{
		HistoryEvent: learningstore.HistoryEvent{EventID: "event-1", EventType: mastery.HistoryEvidenceObservationRecorded,
			OccurredAt: at, ConceptID: "concept-a", EvidenceID: "evidence-a", Payload: payload},
		Sequence: 1,
	}}}
	concept := projectionConcept()
	now := at.Add(time.Hour)

	first, err := RebuildConceptStateFromHistory(context.Background(), repo, "activity-1", concept, now, 2)
	if err != nil {
		t.Fatal(err)
	}
	second, err := RebuildConceptStateFromHistory(context.Background(), repo, "activity-1", concept, now, 2)
	if err != nil {
		t.Fatal(err)
	}
	if first.Level != 1 || second.Level != 1 || repo.calls != 2 {
		t.Fatalf("unexpected replay result: first=%+v second=%+v calls=%d", first, second, repo.calls)
	}
	var persisted mastery.ConceptState
	if err := json.Unmarshal(repo.state, &persisted); err != nil {
		t.Fatal(err)
	}
	if persisted.Level != first.Level || repo.updated.IsZero() {
		t.Fatalf("persisted snapshot does not match returned state: %+v", persisted)
	}
}

func TestRebuildConceptStateFromHistoryRejectsObservationForAnotherConcept(t *testing.T) {
	at := time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)
	observation := mastery.EvidenceObservation{
		ID: "observation-1", ConceptID: "concept-a", EvidenceID: "evidence-a", VariantID: "variant-a",
		AttemptID: "attempt-1", TargetLevel: 1, ObservedLevel: 1, Success: true,
		CreatedAt: at.Format(time.RFC3339Nano),
	}
	payload, err := json.Marshal(map[string]any{"observation": observation})
	if err != nil {
		t.Fatal(err)
	}
	repo := &memoryProjectionRepository{records: []learningstore.HistoryRecord{{
		HistoryEvent: learningstore.HistoryEvent{EventID: "event-1", EventType: mastery.HistoryEvidenceObservationRecorded,
			OccurredAt: at, ConceptID: "concept-a", EvidenceID: "evidence-a", Payload: payload},
		Sequence: 1,
	}}}
	concept := projectionConcept()
	concept.ID = "other-concept"
	if _, err := RebuildConceptStateFromHistory(context.Background(), repo, "activity-1", concept, time.Now().UTC(), 2); err == nil {
		t.Fatal("expected observation for another Concept to be rejected")
	}
}
