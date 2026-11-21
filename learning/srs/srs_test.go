package srs

import (
	"math"
	"testing"
	"time"
)

const t0 = "2026-01-01T12:00:00.000Z"

func TestCreateInitialReviewStateAndDue(t *testing.T) {
	state, err := CreateInitialReviewState("concept-a", "evidence-a", t0)
	if err != nil {
		t.Fatal(err)
	}
	if state.State != ReviewNew || state.DueAt != nil || state.Reps != 0 {
		t.Fatalf("unexpected initial state: %#v", state)
	}
	due, err := IsEvidenceDue(state, t0)
	if err != nil || !due {
		t.Fatalf("new state should be due: due=%v err=%v", due, err)
	}
}

func TestFirstReviewMatchesFSRS5Defaults(t *testing.T) {
	initial, err := CreateInitialReviewState("concept-a", "evidence-a", t0)
	if err != nil {
		t.Fatal(err)
	}
	reviewed, err := ReviewEvidence(initial, GradeGood, t0, nil)
	if err != nil {
		t.Fatal(err)
	}
	if reviewed.State != ReviewActive || math.Abs(reviewed.Stability-3.173) > 1e-12 {
		t.Fatalf("unexpected stability: %.15f", reviewed.Stability)
	}
	if math.Abs(reviewed.Difficulty-5.282434422319005) > 1e-12 {
		t.Fatalf("unexpected difficulty: %.15f", reviewed.Difficulty)
	}
	if reviewed.ScheduledDays < 1 || reviewed.Reps != 1 || reviewed.Lapses != 0 {
		t.Fatalf("unexpected schedule: %#v", reviewed)
	}
	if initial.Reps != 0 {
		t.Fatal("input state was mutated")
	}
}

func TestAgainAfterReviewReducesStabilityAndCountsLapse(t *testing.T) {
	initial, _ := CreateInitialReviewState("c", "e", t0)
	first, err := ReviewEvidence(initial, GradeGood, t0, nil)
	if err != nil {
		t.Fatal(err)
	}
	next := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC).Add(time.Duration(first.ScheduledDays) * 24 * time.Hour).Format(time.RFC3339Nano)
	again, err := ReviewEvidence(first, GradeAgain, next, nil)
	if err != nil {
		t.Fatal(err)
	}
	if again.Stability >= first.Stability || again.Lapses != 1 || again.Reps != 2 {
		t.Fatalf("unexpected lapse update: %#v", again)
	}
}

func TestRetrievabilityAndDueBoundary(t *testing.T) {
	atZero, err := CalculateRetrievability(0, 5)
	if err != nil || atZero != 1 {
		t.Fatalf("retrievability at zero: %v %v", atZero, err)
	}
	short, _ := CalculateRetrievability(1, 5)
	long, _ := CalculateRetrievability(10, 5)
	stable, _ := CalculateRetrievability(10, 10)
	if !(long < short && stable > long) {
		t.Fatalf("unexpected forgetting curve: %v %v %v", short, long, stable)
	}
	initial, _ := CreateInitialReviewState("c", "e", t0)
	reviewed, err := ReviewEvidence(initial, GradeGood, t0, nil)
	if err != nil {
		t.Fatal(err)
	}
	before := time.Time{}
	parsed, _ := time.Parse(time.RFC3339Nano, *reviewed.DueAt)
	before = parsed.Add(-time.Millisecond)
	due, _ := IsEvidenceDue(reviewed, before.Format(time.RFC3339Nano))
	if due {
		t.Fatal("should not be due one millisecond early")
	}
	due, _ = IsEvidenceDue(reviewed, *reviewed.DueAt)
	if !due {
		t.Fatal("should be due at due_at")
	}
}

func TestRejectsInvalidGradeAndNonMonotonicTime(t *testing.T) {
	initial, _ := CreateInitialReviewState("c", "e", t0)
	if _, err := ReviewEvidence(initial, 5, t0, nil); err == nil {
		t.Fatal("expected invalid grade error")
	}
	reviewed, _ := ReviewEvidence(initial, GradeGood, t0, nil)
	if _, err := ReviewEvidence(reviewed, GradeGood, "2025-12-31T12:00:00Z", nil); err == nil {
		t.Fatal("expected timestamp order error")
	}
}
