package runtime

import "sort"

type MasteryLevel string

const (
	MasteryNotAssessed MasteryLevel = "not_assessed"
	MasteryIntroduced  MasteryLevel = "introduced"
	MasteryDeveloping  MasteryLevel = "developing"
	MasteryProficient  MasteryLevel = "proficient"
)

type OperationAssessment struct {
	Operation      string       `json:"operation"`
	Level          MasteryLevel `json:"level"`
	Attempts       int          `json:"attempts"`
	Correct        int          `json:"correct"`
	Incorrect      int          `json:"incorrect"`
	Accuracy       float64      `json:"accuracy"`
	ExerciseCount  int          `json:"exerciseCount"`
	Recommendation string       `json:"recommendation"`
}

type AssessmentSnapshot struct {
	Operations    []OperationAssessment `json:"operations"`
	TotalAttempts int                   `json:"totalAttempts"`
	TotalCorrect  int                   `json:"totalCorrect"`
}

// BuildAssessment derives a conservative view of demonstrated operations from
// the runtime event log. It never promotes a learner to "mastered": the current
// runtime does not yet capture transfer and independent-performance evidence.
func BuildAssessment(events []Event) AssessmentSnapshot {
	type aggregate struct {
		attempts  int
		correct   int
		exercises map[string]struct{}
	}
	byOperation := make(map[string]*aggregate)
	snapshot := AssessmentSnapshot{Operations: []OperationAssessment{}}

	for _, event := range events {
		if event.Type != "answer_submitted" || event.Payload == nil {
			continue
		}
		operation, _ := event.Payload["operation"].(string)
		exerciseID, _ := event.Payload["exerciseId"].(string)
		correct, ok := event.Payload["correct"].(bool)
		if operation == "" || !ok {
			continue
		}
		a := byOperation[operation]
		if a == nil {
			a = &aggregate{exercises: make(map[string]struct{})}
			byOperation[operation] = a
		}
		a.attempts++
		snapshot.TotalAttempts++
		if correct {
			a.correct++
			snapshot.TotalCorrect++
		}
		if exerciseID != "" {
			a.exercises[exerciseID] = struct{}{}
		}
	}

	for operation, a := range byOperation {
		accuracy := 0.0
		if a.attempts > 0 {
			accuracy = float64(a.correct) / float64(a.attempts)
		}
		level := MasteryIntroduced
		recommendation := "repeat_with_new_examples"
		if a.attempts >= 2 {
			level = MasteryDeveloping
			recommendation = "continue_practice"
		}
		// Retries on one item are insufficient: proficiency requires repeated
		// correct performance across at least two different exercises.
		if a.attempts >= 3 && a.correct >= 2 && accuracy >= 0.8 && len(a.exercises) >= 2 {
			level = MasteryProficient
			recommendation = "check_transfer"
		}
		snapshot.Operations = append(snapshot.Operations, OperationAssessment{
			Operation:      operation,
			Level:          level,
			Attempts:       a.attempts,
			Correct:        a.correct,
			Incorrect:      a.attempts - a.correct,
			Accuracy:       accuracy,
			ExerciseCount:  len(a.exercises),
			Recommendation: recommendation,
		})
	}
	sort.Slice(snapshot.Operations, func(i, j int) bool {
		return snapshot.Operations[i].Operation < snapshot.Operations[j].Operation
	})
	return snapshot
}
