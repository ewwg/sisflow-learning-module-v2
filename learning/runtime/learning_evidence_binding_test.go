package runtime

import (
	"encoding/json"
	"os"
	"testing"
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
