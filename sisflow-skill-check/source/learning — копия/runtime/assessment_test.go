package runtime

import "testing"

func TestBuildAssessmentRequiresEvidenceAcrossExercises(t *testing.T) {
	events := []Event{
		{Type: "answer_submitted", Payload: map[string]any{"operation": "identify_features", "exerciseId": "ex-a", "correct": true}},
		{Type: "answer_submitted", Payload: map[string]any{"operation": "identify_features", "exerciseId": "ex-a", "correct": true}},
	}
	got := BuildAssessment(events)
	if len(got.Operations) != 1 {
		t.Fatalf("want one operation, got %d", len(got.Operations))
	}
	if got.Operations[0].Level != MasteryDeveloping {
		t.Fatalf("same-exercise retries must not yield proficiency: %s", got.Operations[0].Level)
	}

	events = append(events,
		Event{Type: "answer_submitted", Payload: map[string]any{"operation": "identify_features", "exerciseId": "ex-b", "correct": true}},
	)
	got = BuildAssessment(events)
	if got.Operations[0].Level != MasteryProficient {
		t.Fatalf("expected proficiency after repeated success across two exercises, got %s", got.Operations[0].Level)
	}
	if got.TotalAttempts != 3 || got.TotalCorrect != 3 {
		t.Fatalf("unexpected totals: %+v", got)
	}
}

func TestBuildAssessmentIgnoresUnrelatedEventsAndMalformedPayloads(t *testing.T) {
	got := BuildAssessment([]Event{
		{Type: "screen_opened", UnitID: "u1"},
		{Type: "answer_submitted", Payload: map[string]any{"correct": true}},
	})
	if got.TotalAttempts != 0 || len(got.Operations) != 0 {
		t.Fatalf("unexpected assessment from non-evidence events: %+v", got)
	}
}
