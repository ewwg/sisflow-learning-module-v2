package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sisflow/learning-module/internal/governance"
)

func TestGovernanceContractsEndpoint(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/api/v1/governance/contracts", nil)
	w := httptest.NewRecorder()
	(&GovernanceHandler{}).ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var body struct {
		Version          int                             `json:"contract_version"`
		Graphs           []governance.ContractDescriptor `json:"graphs"`
		ExecutionEnabled bool                            `json:"execution_enabled"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Version != 1 || len(body.Graphs) != 3 || body.ExecutionEnabled {
		t.Fatalf("unexpected response: %+v", body)
	}
}
func TestGovernanceValidateEndpoint(t *testing.T) {
	g := governance.WorkflowGraph{ContractVersion: 1, ID: "wf", Version: 1, Entry: "start", Nodes: []governance.WorkflowNode{{ID: "start", Kind: "start"}, {ID: "end", Kind: "terminal"}}, Transitions: []governance.WorkflowTransition{{ID: "finish", From: "start", To: "end", Command: "process.complete", Condition: governance.TransitionCondition{Type: "always"}}}}
	raw, _ := json.Marshal(g)
	doc := governance.Document{ContractVersion: 1, GraphType: governance.GraphWorkflow, ID: "wf", Version: 1, Definition: raw}
	body, _ := json.Marshal(doc)
	r := httptest.NewRequest(http.MethodPost, "/api/v1/governance/graphs/validate", bytes.NewReader(body))
	w := httptest.NewRecorder()
	(&GovernanceHandler{}).ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
}
func TestGovernanceWorkflowResolveIsDryRun(t *testing.T) {
	g := governance.WorkflowGraph{ContractVersion: 1, ID: "wf", Version: 1, Entry: "start", Nodes: []governance.WorkflowNode{{ID: "start", Kind: "start"}, {ID: "end", Kind: "terminal"}}, Transitions: []governance.WorkflowTransition{{ID: "finish", From: "start", To: "end", Command: "process.complete", Condition: governance.TransitionCondition{Type: "always"}}}}
	body, _ := json.Marshal(map[string]any{"graph": g, "current_node": "start", "command": "process.complete"})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/governance/workflows/resolve", bytes.NewReader(body))
	w := httptest.NewRecorder()
	(&GovernanceHandler{}).ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var result map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result["execution_performed"] != false {
		t.Fatalf("dry-run endpoint claims execution: %v", result)
	}
}
func TestGovernanceRejectsUnknownRequestFields(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/api/v1/governance/graphs/validate", bytes.NewBufferString(`{"contract_version":1,"graph_type":"workflow","graph_id":"wf","version":1,"definition":{},"unexpected":true}`))
	w := httptest.NewRecorder()
	(&GovernanceHandler{}).ServeHTTP(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}
