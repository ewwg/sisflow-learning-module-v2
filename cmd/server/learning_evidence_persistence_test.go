package main

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/sisflow/learning-module/internal/learningstore"
	learningruntime "github.com/sisflow/learning-module/learning/runtime"
)

type memoryEvidenceHistory struct {
	events map[string]learningstore.HistoryEvent
	calls  int
}

func (m *memoryEvidenceHistory) AppendHistory(_ context.Context, _ string, event learningstore.HistoryEvent) (learningstore.HistoryRecord, error) {
	m.calls++
	if m.events == nil {
		m.events = make(map[string]learningstore.HistoryEvent)
	}
	if existing, ok := m.events[event.EventID]; ok {
		return learningstore.HistoryRecord{HistoryEvent: existing, Sequence: 1}, nil
	}
	m.events[event.EventID] = event
	return learningstore.HistoryRecord{HistoryEvent: event, Sequence: int64(len(m.events))}, nil
}

func TestPersistEvidenceObservationCandidate(t *testing.T) {
	createdAt := time.Date(2026, 11, 18, 17, 0, 0, 123456789, time.UTC)
	events := []learningruntime.Event{{
		Type: "evidence_observation_candidate",
		Payload: map[string]any{
			"valid": true, "evaluation_mode": "backend",
			"observation": map[string]any{
				"id": "observation:attempt-1", "concept_id": "concept-a", "evidence_id": "evidence-a",
				"variant_id": "variant-a", "attempt_id": "attempt-1", "target_level": 2,
				"observed_level": 2, "success": true, "created_at": createdAt.Format(time.RFC3339Nano),
			},
		},
	}}
	repo := &memoryEvidenceHistory{}
	if err := persistEvidenceObservationCandidates(context.Background(), repo, "activity-1", events); err != nil {
		t.Fatal(err)
	}
	if len(repo.events) != 1 {
		t.Fatalf("expected one History event, got %d", len(repo.events))
	}
	saved := repo.events["observation:attempt-1"]
	if saved.EventType != "evidence_observation_recorded" || saved.ConceptID != "concept-a" || saved.EvidenceID != "evidence-a" {
		t.Fatalf("unexpected History event: %#v", saved)
	}
	var payload struct {
		Observation map[string]any `json:"observation"`
	}
	if err := json.Unmarshal(saved.Payload, &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Observation["attempt_id"] != "attempt-1" || payload.Observation["observed_level"] != float64(2) {
		t.Fatalf("unexpected observation payload: %#v", payload.Observation)
	}
	createdAtValue, ok := payload.Observation["created_at"].(string)
	if !ok {
		t.Fatalf("observation created_at has unexpected type: %#v", payload.Observation["created_at"])
	}
	parsedCreatedAt, err := time.Parse(time.RFC3339Nano, createdAtValue)
	if err != nil {
		t.Fatalf("parse normalized observation created_at: %v", err)
	}
	wantCreatedAt := createdAt.UTC().Truncate(time.Microsecond)
	if !parsedCreatedAt.Equal(wantCreatedAt) || !saved.OccurredAt.Equal(wantCreatedAt) {
		t.Fatalf("observation and History timestamps must share PostgreSQL microsecond precision: payload=%s occurred_at=%s want=%s", parsedCreatedAt, saved.OccurredAt, wantCreatedAt)
	}
}

func TestPersistEvidenceObservationCandidateSkipsNonBackendAuthority(t *testing.T) {
	for _, mode := range []string{"client", "hybrid", ""} {
		repo := &memoryEvidenceHistory{}
		err := persistEvidenceObservationCandidates(context.Background(), repo, "activity-1", []learningruntime.Event{{
			Type:    "evidence_observation_candidate",
			Payload: map[string]any{"valid": true, "evaluation_mode": mode, "observation": map[string]any{}},
		}})
		if err != nil {
			t.Fatalf("mode %q: %v", mode, err)
		}
		if len(repo.events) != 0 {
			t.Fatalf("mode %q must not be persisted", mode)
		}
	}
}

func TestPersistEvidenceObservationCandidateRejectsInconsistentFailure(t *testing.T) {
	repo := &memoryEvidenceHistory{}
	err := persistEvidenceObservationCandidates(context.Background(), repo, "activity-1", []learningruntime.Event{{
		Type: "evidence_observation_candidate",
		Payload: map[string]any{
			"valid": true, "evaluation_mode": "backend",
			"observation": map[string]any{
				"id": "observation:attempt-1", "concept_id": "concept-a", "evidence_id": "evidence-a",
				"variant_id": "variant-a", "attempt_id": "attempt-1", "target_level": 1,
				"observed_level": 1, "success": false, "created_at": time.Now().UTC().Format(time.RFC3339Nano),
			},
		},
	}})
	if err == nil {
		t.Fatal("expected inconsistent failed observation to be rejected")
	}
	if len(repo.events) != 0 {
		t.Fatal("invalid observation must not be persisted")
	}
}

func TestPersistEvidenceObservationCandidateCanBeReplayed(t *testing.T) {
	createdAt := time.Date(2026, 11, 18, 17, 0, 0, 0, time.UTC)
	events := []learningruntime.Event{{
		Type: "evidence_observation_candidate",
		Payload: map[string]any{
			"valid": true, "evaluation_mode": "backend",
			"observation": map[string]any{
				"id": "observation:stable-attempt", "concept_id": "concept-a", "evidence_id": "evidence-a",
				"variant_id": "variant-a", "attempt_id": "stable-attempt", "target_level": 1,
				"observed_level": 0, "success": false, "created_at": createdAt.Format(time.RFC3339Nano),
			},
		},
	}}
	repo := &memoryEvidenceHistory{}
	for i := 0; i < 2; i++ {
		if err := persistEvidenceObservationCandidates(context.Background(), repo, "activity-1", events); err != nil {
			t.Fatal(err)
		}
	}
	if repo.calls != 2 {
		t.Fatalf("expected retry to append same idempotency key twice, calls=%d", repo.calls)
	}
	if len(repo.events) != 1 {
		t.Fatalf("replay must leave exactly one History record, got %d", len(repo.events))
	}
}
