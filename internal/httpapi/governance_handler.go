package httpapi

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/sisflow/learning-module/internal/governance"
)

const maxGovernanceRequestBytes = 256 << 10

type GovernanceHandler struct {
	Registry *governance.Registry
	Commands *governance.CommandRegistry
}

func (h *GovernanceHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if h == nil {
		http.Error(w, "governance handler unavailable", http.StatusServiceUnavailable)
		return
	}
	registry := h.Registry
	if registry == nil {
		registry = governance.DefaultRegistry()
	}
	commands := h.Commands
	if commands == nil {
		commands = governance.DefaultCommands()
	}
	switch r.URL.Path {
	case "/api/v1/governance/contracts":
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		writeGovernanceJSON(w, http.StatusOK, map[string]any{"contract_version": governance.ContractVersion, "graphs": governance.Contracts(registry), "commands": commands.List(), "execution_enabled": false})
	case "/api/v1/governance/graphs/validate":
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var doc governance.Document
		if err := decodeGovernanceBody(w, r, &doc); err != nil {
			writeGovernanceError(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := governance.ValidateDocument(doc, registry, commands); err != nil {
			writeGovernanceJSON(w, http.StatusUnprocessableEntity, map[string]any{"valid": false, "error": err.Error()})
			return
		}
		writeGovernanceJSON(w, http.StatusOK, map[string]any{"valid": true, "graph_type": doc.GraphType, "graph_id": doc.ID, "version": doc.Version})
	case "/api/v1/governance/workflows/resolve":
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var input struct {
			Graph       governance.WorkflowGraph `json:"graph"`
			CurrentNode string                   `json:"current_node"`
			Command     string                   `json:"command"`
			Context     map[string]any           `json:"context"`
		}
		if err := decodeGovernanceBody(w, r, &input); err != nil {
			writeGovernanceError(w, http.StatusBadRequest, err.Error())
			return
		}
		if input.Context == nil {
			input.Context = map[string]any{}
		}
		raw, err := json.Marshal(input.Graph)
		if err != nil {
			writeGovernanceError(w, http.StatusBadRequest, "invalid graph")
			return
		}
		doc := governance.Document{ContractVersion: governance.ContractVersion, GraphType: governance.GraphWorkflow, ID: input.Graph.ID, Version: input.Graph.Version, Definition: raw}
		if err = governance.ValidateDocument(doc, registry, commands); err != nil {
			writeGovernanceJSON(w, http.StatusUnprocessableEntity, map[string]any{"resolved": false, "error": err.Error()})
			return
		}
		transition, err := governance.NewWorkflowRuntime(commands).Resolve(input.Graph, input.CurrentNode, input.Command, input.Context)
		if err != nil {
			writeGovernanceJSON(w, http.StatusConflict, map[string]any{"resolved": false, "error": err.Error()})
			return
		}
		writeGovernanceJSON(w, http.StatusOK, map[string]any{"resolved": true, "transition": transition, "execution_performed": false})
	default:
		http.NotFound(w, r)
	}
}

func decodeGovernanceBody(w http.ResponseWriter, r *http.Request, target any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxGovernanceRequestBytes)
	defer r.Body.Close()
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(target); err != nil {
		return err
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		if err == nil {
			return io.ErrUnexpectedEOF
		}
		return err
	}
	return nil
}
func writeGovernanceJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func writeGovernanceError(w http.ResponseWriter, status int, message string) {
	writeGovernanceJSON(w, status, map[string]any{"error": message})
}
