package runtime

import (
	"encoding/json"
	"os"
	"testing"
	"time"
)

func TestEvaluateCarriesExplicitLearningEvidenceBinding(t *testing.T) {
	binding := &LearningEvidenceBinding{
		ConceptID:      "skirt_silhouette_identification",
		EvidenceID:     "identify_a_line_silhouette",
		VariantID:      "ex-a-line",
		TargetLevel:    1,
		MechanicID:     "single_choice",
		EvaluationMode: "backend",
	}
	ex := Exercise{ID: "ex-a-line", Type: "single_choice", Operation: "identify_features", CorrectAnswer: "a", Learning: binding}
	got, err := Evaluate(ex, "answer", "a")
	if err != nil {
		t.Fatal(err)
	}
	if got.Learning == nil || got.Learning.EvidenceID != binding.EvidenceID {
		t.Fatalf("learning binding not propagated: %#v", got.Learning)
	}
	if got.Learning == binding {
		t.Fatal("evaluation must own a copy of the authored binding")
	}
}

func TestEvaluateRejectsIncompleteLearningEvidenceBinding(t *testing.T) {
	ex := Exercise{ID: "bad", Type: "single_choice", Operation: "identify_features", CorrectAnswer: "a", Learning: &LearningEvidenceBinding{ConceptID: "concept"}}
	if _, err := Evaluate(ex, "answer", "a"); err == nil {
		t.Fatal("expected incomplete binding error")
	}
}

func TestSkirtSilhouetteExercisesHaveExplicitLearningBindings(t *testing.T) {
	data, err := os.ReadFile("../courses/skirt-silhouette-mvp/config/default.json")
	if err != nil {
		t.Fatal(err)
	}
	var bundle CourseBundle
	if err := json.Unmarshal(data, &bundle); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"ex-a-line": "identify_a_line_silhouette", "ex-straight": "identify_straight_silhouette"}
	for exerciseID, evidenceID := range want {
		exercise, ok := bundle.Exercises[exerciseID]
		if !ok {
			t.Fatalf("exercise %q missing", exerciseID)
		}
		if exercise.Learning == nil {
			t.Fatalf("exercise %q has no learning binding", exerciseID)
		}
		if exercise.Learning.ConceptID != "skirt_silhouette_identification" || exercise.Learning.EvidenceID != evidenceID || exercise.Learning.VariantID != exerciseID || exercise.Learning.TargetLevel != 1 || exercise.Learning.MechanicID != "single_choice" || exercise.Learning.EvaluationMode != "backend" {
			t.Fatalf("unexpected binding for %s: %+v", exerciseID, exercise.Learning)
		}
	}
}

func TestReviewGradeForEvaluationUsesOnlyObjectiveOutcome(t *testing.T) {
	cases := []struct {
		name       string
		evaluation Evaluation
		want       int
	}{
		{name: "correct", evaluation: Evaluation{Correct: true}, want: 3},
		{name: "partial", evaluation: Evaluation{PartialCredit: 0.5}, want: 2},
		{name: "incorrect", evaluation: Evaluation{}, want: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := reviewGradeForEvaluation(tc.evaluation); got != tc.want {
				t.Fatalf("reviewGradeForEvaluation()=%d, want %d", got, tc.want)
			}
		})
	}
}

func TestEvidenceObservationCandidateMapsSuccessFailureAndPartialSeparately(t *testing.T) {
	binding := &LearningEvidenceBinding{
		ConceptID: "concept-a", EvidenceID: "evidence-a", VariantID: "variant-a",
		TargetLevel: 2, MechanicID: "multi_choice", EvaluationMode: "backend",
	}
	submittedAt := time.Date(2026, 11, 27, 10, 30, 0, 123456789, time.FixedZone("test", 2*60*60))
	cases := []struct {
		name        string
		evaluation  Evaluation
		wantLevel   int
		wantSuccess bool
		wantReview  int
	}{
		{name: "success", evaluation: Evaluation{Learning: binding, AttemptID: "success-1", SubmittedAt: submittedAt, Correct: true}, wantLevel: 2, wantSuccess: true, wantReview: 3},
		{name: "failure", evaluation: Evaluation{Learning: binding, AttemptID: "failure-1", SubmittedAt: submittedAt}, wantLevel: 0, wantSuccess: false, wantReview: 1},
		{name: "partial", evaluation: Evaluation{Learning: binding, AttemptID: "partial-1", SubmittedAt: submittedAt, PartialCredit: 0.5, Result: EvaluationPartial}, wantLevel: 0, wantSuccess: false, wantReview: 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			candidate := buildEvidenceObservationCandidate(tc.evaluation, MetricsSnapshot{AttemptsOnScreen: 2, ConsecutiveWrong: 1, HintsUsed: 1})
			if candidate == nil || candidate["valid"] != true || candidate["evaluation_mode"] != "backend" {
				t.Fatalf("unexpected candidate envelope: %#v", candidate)
			}
			if candidate["review_grade"] != tc.wantReview {
				t.Fatalf("review_grade=%v, want %d", candidate["review_grade"], tc.wantReview)
			}
			performance, ok := candidate["performance"].(MetricsSnapshot)
			if !ok || performance.AttemptsOnScreen != 2 || performance.HintsUsed != 1 {
				t.Fatalf("performance metrics were not attached to evaluated attempt: %#v", candidate["performance"])
			}
			observation, ok := candidate["observation"].(map[string]any)
			if !ok {
				t.Fatalf("observation has unexpected type: %#v", candidate["observation"])
			}
			if observation["observed_level"] != tc.wantLevel || observation["success"] != tc.wantSuccess {
				t.Fatalf("observation outcome level=%v success=%v, want level=%d success=%v", observation["observed_level"], observation["success"], tc.wantLevel, tc.wantSuccess)
			}
			if observation["attempt_id"] != tc.evaluation.AttemptID || observation["target_level"] != 2 {
				t.Fatalf("observation identity/target mismatch: %#v", observation)
			}
			createdAt, ok := observation["created_at"].(string)
			if !ok {
				t.Fatalf("created_at has unexpected type: %#v", observation["created_at"])
			}
			parsed, err := time.Parse(time.RFC3339Nano, createdAt)
			if err != nil || !parsed.Equal(submittedAt) {
				t.Fatalf("created_at=%q parsed=%v err=%v, want %v", createdAt, parsed, err, submittedAt)
			}
		})
	}
	if candidate := buildEvidenceObservationCandidate(Evaluation{AttemptID: "no-binding"}, MetricsSnapshot{}); candidate != nil {
		t.Fatalf("unbound evaluation must not create EvidenceObservation: %#v", candidate)
	}
}
