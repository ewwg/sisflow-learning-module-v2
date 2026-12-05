package ai

import "testing"

func TestDecisionEngineClassifiesAnalyticsAndSuggestsReadSources(t *testing.T) {
	role := NewRoleEngine().Resolve("curator", "")
	got := NewDecisionEngine().Decide(DecisionInput{Role: role, Message: "Покажи мои метрики и историю сессий"})
	if got.Intent != "analytics" || !got.ContextNeeded || got.ResponseMode != "analysis" {
		t.Fatalf("unexpected decision: %+v", got)
	}
	if len(got.SuggestedSources) == 0 || got.ActionClass != "read_only_or_no_action" {
		t.Fatalf("missing bounded source/action classification: %+v", got)
	}
}

func TestDecisionEngineDoesNotInferPsychologicalState(t *testing.T) {
	role := NewRoleEngine().Resolve("psychologist", "")
	got := NewDecisionEngine().Decide(DecisionInput{Role: role, Message: "Мне тревожно"})
	if got.Intent != "reflection" || len(got.SafetyBoundaries) == 0 {
		t.Fatalf("unexpected decision: %+v", got)
	}
	if got.ContextNeeded {
		t.Fatal("ordinary reflection should not trigger telemetry retrieval")
	}
	if got.SystemInstruction() == "" {
		t.Fatal("missing decision instruction")
	}
}

func TestDecisionEngineDefaultsToDialogue(t *testing.T) {
	role := NewRoleEngine().Resolve("trainer", "")
	got := NewDecisionEngine().Decide(DecisionInput{Role: role, Message: "Привет"})
	if got.Intent != "dialogue" || got.ContextNeeded {
		t.Fatalf("unexpected decision: %+v", got)
	}
}

func TestDecisionEngineRecognizesContinuityRequests(t *testing.T) {
	role := NewRoleEngine().Resolve("curator", "")
	got := NewDecisionEngine().Decide(DecisionInput{Role: role, Message: "Продолжи то, что мы обсуждали в прошлый раз"})
	if got.Intent != "continuity" || !got.ContextNeeded || len(got.SuggestedSources) == 0 {
		t.Fatalf("unexpected decision: %+v", got)
	}
}
