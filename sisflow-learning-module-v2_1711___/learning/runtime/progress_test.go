package runtime

import "testing"

func ptr(s string) *string { return &s }

func TestProgressEngineUsesDeclaredCourseTransitions(t *testing.T) {
	units := []CourseUnit{
		{ID: "question", OnCorrect: ptr("next-topic"), OnWrong: ptr("remedial"), Next: ptr("next-topic")},
		{ID: "remedial"},
		{ID: "next-topic"},
	}
	engine := NewProgressEngine()

	correct := true
	target, reason := engine.DecideNext(units[0], units, 0, CourseActionContext{LastEvaluationCorrect: &correct})
	if target != "next-topic" || reason != "answer_correct" {
		t.Fatalf("correct route = (%q, %q)", target, reason)
	}
	wrong := false
	target, reason = engine.DecideNext(units[0], units, 0, CourseActionContext{LastEvaluationCorrect: &wrong})
	if target != "remedial" || reason != "answer_incorrect" {
		t.Fatalf("wrong route = (%q, %q)", target, reason)
	}
	target, reason = engine.DecideNext(units[0], units, 0, CourseActionContext{ForceNext: true})
	if target != "next-topic" || reason != "forced_next" {
		t.Fatalf("forced route = (%q, %q)", target, reason)
	}
}

func TestProgressEngineUsesOnIncompleteTransition(t *testing.T) {
	units := []CourseUnit{
		{ID: "question", Type: "exercise", OnIncomplete: ptr("remedial"), Next: ptr("next-topic")},
		{ID: "remedial"},
		{ID: "next-topic"},
	}
	engine := NewProgressEngine()
	engine.OnUnitOpened("question")
	target, reason := engine.DecideNext(units[0], units, 0, CourseActionContext{ExerciseIncomplete: true})
	if target != "remedial" || reason != "answer_incomplete" {
		t.Fatalf("incomplete route = (%q, %q), want remedial/answer_incomplete", target, reason)
	}
}

func TestProgressEngineTracksVisitsAttemptsAndCompletion(t *testing.T) {
	engine := NewProgressEngine()
	engine.OnUnitOpened("exercise-1")
	engine.OnAnswer("exercise-1", false)
	engine.OnAnswer("exercise-1", true)
	engine.CompleteUnit("exercise-1", false)

	snapshot := engine.Snapshot("topic-2", []CourseUnit{{ID: "exercise-1"}, {ID: "topic-2"}})
	if snapshot.Completed != 1 || snapshot.Total != 2 || snapshot.CurrentUnitID != "topic-2" {
		t.Fatalf("unexpected snapshot totals: %+v", snapshot)
	}
	state := snapshot.Units[0]
	if state.Status != UnitCompleted || state.Visits != 1 || state.Attempts != 2 || state.Correct != 1 || state.Incorrect != 1 {
		t.Fatalf("unexpected unit state: %+v", state)
	}
}

func TestProgressEngineKeepsSkippedDistinctFromCompleted(t *testing.T) {
	engine := NewProgressEngine()
	engine.OnUnitOpened("optional")
	engine.CompleteUnit("optional", true)
	snapshot := engine.Snapshot("next", []CourseUnit{{ID: "optional"}, {ID: "next"}})
	if snapshot.Skipped != 1 || snapshot.Completed != 0 || snapshot.Units[0].Status != UnitSkipped {
		t.Fatalf("skip must remain distinct: %+v", snapshot)
	}
}

func TestCourseRuntimeUsesOnIncompleteTransition(t *testing.T) {
	course := CourseDefinition{ID: "incomplete-route", Entry: "question", Units: []CourseUnit{
		{ID: "question", Type: "exercise", OnIncomplete: ptr("remedial"), Next: ptr("next-topic")},
		{ID: "remedial"},
		{ID: "next-topic"},
	}}
	runtime, err := NewCourseRuntime(course)
	if err != nil {
		t.Fatal(err)
	}
	result, err := runtime.HandleAction(ActionNext, CourseActionContext{ExerciseIncomplete: true, UseNextTarget: true, NextTarget: "remedial"})
	if err != nil {
		t.Fatal(err)
	}
	if result.UnitID != "remedial" {
		t.Fatalf("on_incomplete route opened %q, want remedial", result.UnitID)
	}
}

func TestCourseRuntimeHonorsProgressEngineEndOfCourseDecision(t *testing.T) {
	course := CourseDefinition{
		ID:    "finish-test",
		Entry: "last",
		Units: []CourseUnit{{ID: "last"}},
	}
	runtime, err := NewCourseRuntime(course)
	if err != nil {
		t.Fatalf("create course runtime: %v", err)
	}
	_, err = runtime.HandleAction(ActionNext, CourseActionContext{UseNextTarget: true, NextTarget: ""})
	if err != nil {
		t.Fatalf("advance to finished state: %v", err)
	}
	if !runtime.IsFinished() {
		t.Fatal("empty progress-engine target must finish the course, not use sequential fallback")
	}
}

func TestProgressEngineResetClearsOldRouteState(t *testing.T) {
	engine := NewProgressEngine()
	engine.OnUnitOpened("u1")
	engine.CompleteUnit("u1", false)
	engine.Reset()
	snapshot := engine.Snapshot("u1", []CourseUnit{{ID: "u1"}})
	if snapshot.Completed != 0 || snapshot.Units[0].Status != UnitNotStarted || snapshot.Units[0].Visits != 0 {
		t.Fatalf("reset retained previous route state: %+v", snapshot)
	}
}

func TestFinishedProgressExcludesUnvisitedConditionalUnitsFromTotal(t *testing.T) {
	engine := NewProgressEngine()
	units := []CourseUnit{
		{ID: "welcome"},
		{ID: "question"},
		{ID: "remedial"},
		{ID: "summary"},
	}
	for _, id := range []string{"welcome", "question", "summary"} {
		engine.OnUnitOpened(id)
		engine.CompleteUnit(id, false)
	}

	active := engine.SnapshotWithFinished("summary", units, false)
	if active.Total != 4 {
		t.Fatalf("active course must retain full denominator, got %d", active.Total)
	}
	finished := engine.SnapshotWithFinished("summary", units, true)
	if finished.Total != 3 || finished.CourseTotal != 4 || finished.Completed != 3 {
		t.Fatalf("finished route must count only entered units: %+v", finished)
	}
	if len(finished.Units) != 4 || finished.Units[2].Status != UnitNotStarted {
		t.Fatalf("unvisited conditional unit must remain visible as not_started: %+v", finished.Units)
	}
}

func TestProgressEngineDerivesExerciseTerminalStatuses(t *testing.T) {
	tests := []struct {
		name    string
		answers []bool
		skipped bool
		want    UnitProgressStatus
	}{
		{name: "no answer", want: UnitIncomplete},
		{name: "only incorrect", answers: []bool{false, false}, want: UnitIncorrect},
		{name: "incorrect then corrected", answers: []bool{false, true}, want: UnitCompleted},
		{name: "explicit skip", answers: []bool{false}, skipped: true, want: UnitSkipped},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := NewProgressEngine()
			engine.OnUnitOpened("exercise")
			for _, correct := range tt.answers {
				engine.OnAnswer("exercise", correct)
			}
			engine.CompleteExercise("exercise", tt.skipped)
			snapshot := engine.Snapshot("", []CourseUnit{{ID: "exercise", Type: "exercise"}})
			got := snapshot.Units[0].Status
			if got != tt.want {
				t.Fatalf("status = %q, want %q", got, tt.want)
			}
			if tt.want == UnitIncomplete && snapshot.Incomplete != 1 {
				t.Fatalf("incomplete counter = %d, want 1", snapshot.Incomplete)
			}
			if tt.want == UnitIncorrect && snapshot.Incorrect != 1 {
				t.Fatalf("incorrect counter = %d, want 1", snapshot.Incorrect)
			}
		})
	}
}

func TestUnvisitedExerciseRemainsNotStartedAfterDirectTreeNavigation(t *testing.T) {
	engine := NewProgressEngine()
	units := []CourseUnit{
		{ID: "first", Type: "exercise"},
		{ID: "middle", Type: "exercise"},
		{ID: "last", Type: "exercise"},
	}
	engine.OnUnitOpened("first")
	engine.CompleteExercise("first", false)
	engine.OnUnitOpened("last")
	snapshot := engine.Snapshot("last", units)
	if snapshot.Units[1].Status != UnitNotStarted {
		t.Fatalf("unvisited intermediate exercise must remain not_started, got %q", snapshot.Units[1].Status)
	}
}
