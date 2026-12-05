package ai

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
)

type orchestratorProvider struct {
	outputs []string
	calls   [][]Message
}

func (p *orchestratorProvider) Chat(_ context.Context, _ Config, messages []Message) (string, error) {
	p.calls = append(p.calls, append([]Message(nil), messages...))
	if len(p.outputs) == 0 {
		return "", errors.New("no configured output")
	}
	out := p.outputs[0]
	p.outputs = p.outputs[1:]
	return out, nil
}

type orchestratorReader struct {
	requests []DataReadRequest
	result   DataReadResult
	err      error
}

func (r *orchestratorReader) Read(_ context.Context, userID string, req DataReadRequest) (DataReadResult, error) {
	if userID != "local-user" {
		return DataReadResult{}, errors.New("unexpected user scope")
	}
	r.requests = append(r.requests, req)
	return r.result, r.err
}

func TestParseOrchestratorPlan(t *testing.T) {
	plan, err := parseOrchestratorPlan("```json\n{\"reads\":[{\"source_id\":\"answers\",\"limit\":5}]}\n```")
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Reads) != 1 || plan.Reads[0].SourceID != "answers" {
		t.Fatalf("unexpected plan: %+v", plan)
	}
	if _, err := parseOrchestratorPlan(`{"reads":[],"write":true}`); err == nil {
		t.Fatal("expected unknown field rejection")
	}
}

func TestValidateOrchestratorReadAllowsOnlyRegisteredFilters(t *testing.T) {
	if _, ok := validateOrchestratorRead(OrchestratorRead{SourceID: "journal", Limit: 10}); ok {
		t.Fatal("unavailable source must be rejected")
	}
	if _, ok := validateOrchestratorRead(OrchestratorRead{SourceID: "answers", Query: "free text"}); ok {
		t.Fatal("unsupported filter must be rejected")
	}
	req, ok := validateOrchestratorRead(OrchestratorRead{SourceID: "answers", SessionID: "s1", Limit: 999})
	if !ok || req.Limit != maxOrchestratorReadLimit || req.SessionID != "s1" {
		t.Fatalf("unexpected validated request: %+v, %t", req, ok)
	}
	if _, ok := validateOrchestratorRead(OrchestratorRead{SourceID: "telemetry", From: "not-a-date"}); ok {
		t.Fatal("invalid timestamp must be rejected")
	}
}

func TestOrchestratorPlansReadsAndPassesEvidenceToFinalAnswer(t *testing.T) {
	provider := &orchestratorProvider{outputs: []string{
		`{"reads":[{"source_id":"answers","session_id":"session-1","limit":5},{"source_id":"journal","limit":10}]}`,
		"Ответ с учётом найденных ответов.",
	}}
	service := NewService(Config{Enabled: true, Provider: "openai-compatible", APIKey: "test", Model: "test-model"}, provider)
	evidence, _ := json.Marshal(map[string]any{"answer": "A", "correct": false})
	reader := &orchestratorReader{result: DataReadResult{SourceID: "answers", Records: []ContextEvidence{{SourceID: "answers", RecordID: "42", Value: evidence, ConfidenceKind: DataConfidenceRecorded}}}}
	got, err := NewOrchestrator(service, reader).Chat(context.Background(), "local-user", []Message{{Role: "user", Content: "Разбери мой ответ"}})
	if err != nil {
		t.Fatal(err)
	}
	if got.Answer != "Ответ с учётом найденных ответов." || got.RecordsRead != 1 {
		t.Fatalf("unexpected result: %+v", got)
	}
	if len(reader.requests) != 1 || reader.requests[0].SourceID != "answers" {
		t.Fatalf("unexpected reads: %+v", reader.requests)
	}
	if len(provider.calls) != 2 {
		t.Fatalf("expected planner and final model calls, got %d", len(provider.calls))
	}
	last := provider.calls[1][len(provider.calls[1])-1].Content
	if !contains(last, `"record_id":"42"`) {
		t.Fatalf("evidence not passed to final model: %s", last)
	}
}

func TestOrchestratorFallsBackWhenPlanIsInvalid(t *testing.T) {
	provider := &orchestratorProvider{outputs: []string{"not json", "обычный ответ"}}
	service := NewService(Config{Enabled: true, Provider: "openai-compatible", APIKey: "test", Model: "test-model"}, provider)
	reader := &orchestratorReader{}
	got, err := NewOrchestrator(service, reader).Chat(context.Background(), "local-user", []Message{{Role: "user", Content: "Привет"}})
	if err != nil {
		t.Fatal(err)
	}
	if got.Answer != "обычный ответ" || got.PlanningSkipped != "invalid_plan" || len(reader.requests) != 0 {
		t.Fatalf("unexpected fallback: %+v reads=%d", got, len(reader.requests))
	}
}

func contains(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && indexOf(s, sub) >= 0)
}
func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

func TestOrchestratorSkipsPlannerWhenDecisionSaysNoContext(t *testing.T) {
	provider := &orchestratorProvider{outputs: []string{"Простой ответ без чтения данных."}}
	service := NewService(Config{Enabled: true, Provider: "openai-compatible", APIKey: "test", Model: "test-model"}, provider)
	reader := &orchestratorReader{}
	got, err := NewOrchestrator(service, reader).ChatWithDecision(context.Background(), "local-user", []Message{{Role: "user", Content: "Привет"}}, Decision{ContextNeeded: false})
	if err != nil {
		t.Fatal(err)
	}
	if got.Answer != "Простой ответ без чтения данных." || got.PlanningSkipped != "decision_context_not_needed" {
		t.Fatalf("unexpected result: %+v", got)
	}
	if len(provider.calls) != 1 || len(reader.requests) != 0 {
		t.Fatalf("expected one model call and no reads; calls=%d reads=%d", len(provider.calls), len(reader.requests))
	}
}
