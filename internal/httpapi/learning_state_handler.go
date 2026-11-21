package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/sisflow/learning-module/internal/learningstore"
	"github.com/sisflow/learning-module/learning/mastery"
	"github.com/sisflow/learning-module/learning/skilllevel"
)

const maxLearningStateBody = 1 << 20 // 1 MiB

// LearningStateRepository is the persistence boundary used by the HTTP API.
// Ownership is resolved by the repository from the supplied activity session.
type LearningStateRepository interface {
	SaveConceptState(ctx context.Context, sessionID, conceptID string, state json.RawMessage, updatedAt time.Time) error
	GetConceptState(ctx context.Context, sessionID, conceptID string) (json.RawMessage, error)
	SaveMechanicState(ctx context.Context, sessionID, conceptID, mechanicID string, state json.RawMessage, updatedAt time.Time) error
	GetMechanicState(ctx context.Context, sessionID, conceptID, mechanicID string) (json.RawMessage, error)
	SaveReviewState(ctx context.Context, sessionID, conceptID, evidenceID string, state json.RawMessage, updatedAt time.Time) error
	GetReviewState(ctx context.Context, sessionID, conceptID, evidenceID string) (json.RawMessage, error)
	AppendHistory(ctx context.Context, sessionID string, event learningstore.HistoryEvent) (learningstore.HistoryRecord, error)
	ListHistory(ctx context.Context, sessionID string, afterSequence int64, limit int) ([]learningstore.HistoryRecord, error)
}

type LearningStateHandler struct {
	Repository     LearningStateRepository
	SkillMappings  []skilllevel.Mapping
	SkillPolicies  []skilllevel.SkillPolicy
	MappingVersion string
}

type stateRequest struct {
	State     json.RawMessage `json:"state"`
	UpdatedAt time.Time       `json:"updated_at"`
}

func (h *LearningStateHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if h == nil || h.Repository == nil {
		http.Error(w, "learning state persistence is not configured", http.StatusServiceUnavailable)
		return
	}
	sessionID := strings.TrimSpace(r.Header.Get("X-Session-Id"))
	if sessionID == "" || sessionID == "anonymous" {
		http.Error(w, "X-Session-Id header with an activity session id is required", http.StatusBadRequest)
		return
	}
	path := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v1/learning-state"), "/")
	parts := strings.Split(path, "/")
	if path == "" {
		http.NotFound(w, r)
		return
	}

	switch {
	case len(parts) == 2 && parts[0] == "concepts":
		h.handleConcept(w, r, sessionID, parts[1])
	case len(parts) == 4 && parts[0] == "concepts" && parts[2] == "mechanics":
		h.handleMechanic(w, r, sessionID, parts[1], parts[3])
	case len(parts) == 4 && parts[0] == "concepts" && parts[2] == "reviews":
		h.handleReview(w, r, sessionID, parts[1], parts[3])
	case len(parts) == 1 && parts[0] == "history":
		h.handleHistory(w, r, sessionID)
	case len(parts) == 1 && parts[0] == "skills":
		h.handleSkills(w, r, sessionID)
	default:
		http.NotFound(w, r)
	}
}

func (h *LearningStateHandler) handleSkills(w http.ResponseWriter, r *http.Request, sessionID string) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if len(h.SkillMappings) == 0 {
		http.Error(w, "Skill mappings are not configured", http.StatusServiceUnavailable)
		return
	}
	states := make(map[string]mastery.ConceptState)
	for _, mapping := range h.SkillMappings {
		if _, loaded := states[mapping.ConceptID]; loaded {
			continue
		}
		raw, err := h.Repository.GetConceptState(r.Context(), sessionID, mapping.ConceptID)
		if errors.Is(err, learningstore.ErrNotFound) {
			continue
		}
		if err != nil {
			writeLearningStoreError(w, err, "load Skill ConceptState")
			return
		}
		var state mastery.ConceptState
		if err := json.Unmarshal(raw, &state); err != nil {
			http.Error(w, "stored ConceptState is invalid", http.StatusInternalServerError)
			return
		}
		if state.ConceptID != "" && state.ConceptID != mapping.ConceptID {
			http.Error(w, "stored ConceptState belongs to another Concept", http.StatusInternalServerError)
			return
		}
		state.ConceptID = mapping.ConceptID
		states[mapping.ConceptID] = state
	}
	projected, err := skilllevel.ProjectConfigured(skilllevel.MappingFile{Version: h.MappingVersion, Mappings: h.SkillMappings, Policies: h.SkillPolicies}, states)
	if err != nil {
		http.Error(w, "project SkillLevel", http.StatusInternalServerError)
		return
	}
	writeLearningJSON(w, http.StatusOK, map[string]any{"skills": projected})
}

func (h *LearningStateHandler) handleConcept(w http.ResponseWriter, r *http.Request, sessionID, conceptID string) {
	switch r.Method {
	case http.MethodGet:
		state, err := h.Repository.GetConceptState(r.Context(), sessionID, conceptID)
		if errors.Is(err, learningstore.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			writeLearningStoreError(w, err, "load ConceptState")
			return
		}
		writeLearningJSON(w, http.StatusOK, map[string]any{"concept_id": conceptID, "state": state})
	case http.MethodPut, http.MethodPost:
		var req stateRequest
		if !decodeLearningJSON(w, r, &req) {
			return
		}
		if !validJSONObject(req.State) {
			http.Error(w, "state must be a JSON object", http.StatusBadRequest)
			return
		}
		if req.UpdatedAt.IsZero() {
			req.UpdatedAt = time.Now().UTC()
		}
		if err := h.Repository.SaveConceptState(r.Context(), sessionID, conceptID, req.State, req.UpdatedAt); err != nil {
			writeLearningStoreError(w, err, "save ConceptState")
			return
		}
		writeLearningJSON(w, http.StatusOK, map[string]any{"ok": true, "concept_id": conceptID, "updated_at": req.UpdatedAt.UTC()})
	default:
		w.Header().Set("Allow", "GET, POST, PUT")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *LearningStateHandler) handleMechanic(w http.ResponseWriter, r *http.Request, sessionID, conceptID, mechanicID string) {
	if r.Method == http.MethodGet {
		state, err := h.Repository.GetMechanicState(r.Context(), sessionID, conceptID, mechanicID)
		if errors.Is(err, learningstore.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			writeLearningStoreError(w, err, "load ConceptMechanicState")
			return
		}
		writeLearningJSON(w, http.StatusOK, map[string]any{"concept_id": conceptID, "mechanic_id": mechanicID, "state": state})
		return
	}
	if r.Method != http.MethodPut && r.Method != http.MethodPost {
		w.Header().Set("Allow", "GET, POST, PUT")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req stateRequest
	if !decodeLearningJSON(w, r, &req) {
		return
	}
	if !validJSONObject(req.State) {
		http.Error(w, "state must be a JSON object", http.StatusBadRequest)
		return
	}
	if req.UpdatedAt.IsZero() {
		req.UpdatedAt = time.Now().UTC()
	}
	if err := h.Repository.SaveMechanicState(r.Context(), sessionID, conceptID, mechanicID, req.State, req.UpdatedAt); err != nil {
		writeLearningStoreError(w, err, "save ConceptMechanicState")
		return
	}
	writeLearningJSON(w, http.StatusOK, map[string]any{"ok": true, "concept_id": conceptID, "mechanic_id": mechanicID, "updated_at": req.UpdatedAt.UTC()})
}

func (h *LearningStateHandler) handleReview(w http.ResponseWriter, r *http.Request, sessionID, conceptID, evidenceID string) {
	switch r.Method {
	case http.MethodGet:
		state, err := h.Repository.GetReviewState(r.Context(), sessionID, conceptID, evidenceID)
		if errors.Is(err, learningstore.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			writeLearningStoreError(w, err, "load EvidenceReviewState")
			return
		}
		writeLearningJSON(w, http.StatusOK, map[string]any{"concept_id": conceptID, "evidence_id": evidenceID, "state": state})
	case http.MethodPut, http.MethodPost:
		var req stateRequest
		if !decodeLearningJSON(w, r, &req) {
			return
		}
		if !validJSONObject(req.State) {
			http.Error(w, "state must be a JSON object", http.StatusBadRequest)
			return
		}
		if req.UpdatedAt.IsZero() {
			req.UpdatedAt = time.Now().UTC()
		}
		if err := h.Repository.SaveReviewState(r.Context(), sessionID, conceptID, evidenceID, req.State, req.UpdatedAt); err != nil {
			writeLearningStoreError(w, err, "save EvidenceReviewState")
			return
		}
		writeLearningJSON(w, http.StatusOK, map[string]any{"ok": true, "concept_id": conceptID, "evidence_id": evidenceID, "updated_at": req.UpdatedAt.UTC()})
	default:
		w.Header().Set("Allow", "GET, POST, PUT")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

type historyAppendRequest struct {
	EventID    string          `json:"event_id"`
	EventType  string          `json:"event_type"`
	OccurredAt time.Time       `json:"occurred_at"`
	ConceptID  string          `json:"concept_id"`
	EvidenceID string          `json:"evidence_id"`
	Payload    json.RawMessage `json:"payload"`
}

func (h *LearningStateHandler) handleHistory(w http.ResponseWriter, r *http.Request, sessionID string) {
	switch r.Method {
	case http.MethodPost:
		var req historyAppendRequest
		if !decodeLearningJSON(w, r, &req) {
			return
		}
		if strings.TrimSpace(req.EventID) == "" || strings.TrimSpace(req.EventType) == "" {
			http.Error(w, "event_id and event_type are required", http.StatusBadRequest)
			return
		}
		if len(req.Payload) == 0 {
			req.Payload = json.RawMessage(`{}`)
		}
		if !validJSONObject(req.Payload) {
			http.Error(w, "payload must be a JSON object", http.StatusBadRequest)
			return
		}
		if req.OccurredAt.IsZero() {
			req.OccurredAt = time.Now().UTC()
		}
		record, err := h.Repository.AppendHistory(r.Context(), sessionID, learningstore.HistoryEvent{EventID: req.EventID, EventType: req.EventType, OccurredAt: req.OccurredAt, ConceptID: req.ConceptID, EvidenceID: req.EvidenceID, Payload: req.Payload})
		if err != nil {
			writeLearningStoreError(w, err, "append learning history")
			return
		}
		writeLearningJSON(w, http.StatusCreated, record)
	case http.MethodGet:
		after := int64(0)
		if raw := r.URL.Query().Get("after_sequence"); raw != "" {
			parsed, err := strconv.ParseInt(raw, 10, 64)
			if err != nil || parsed < 0 {
				http.Error(w, "after_sequence must be a non-negative integer", http.StatusBadRequest)
				return
			}
			after = parsed
		}
		limit := 100
		if raw := r.URL.Query().Get("limit"); raw != "" {
			parsed, err := strconv.Atoi(raw)
			if err != nil || parsed < 1 || parsed > 500 {
				http.Error(w, "limit must be between 1 and 500", http.StatusBadRequest)
				return
			}
			limit = parsed
		}
		events, err := h.Repository.ListHistory(r.Context(), sessionID, after, limit)
		if err != nil {
			writeLearningStoreError(w, err, "list learning history")
			return
		}
		writeLearningJSON(w, http.StatusOK, map[string]any{"events": events, "after_sequence": after, "limit": limit})
	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func decodeLearningJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxLearningStateBody)
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(dst); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return false
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		http.Error(w, "request must contain exactly one JSON value", http.StatusBadRequest)
		return false
	}
	return true
}

func validJSONObject(raw json.RawMessage) bool {
	var object map[string]json.RawMessage
	return json.Unmarshal(raw, &object) == nil && object != nil
}

func writeLearningJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeLearningStoreError(w http.ResponseWriter, err error, operation string) {
	if errors.Is(err, learningstore.ErrInvalidSession) {
		http.Error(w, "unknown or invalid activity session", http.StatusBadRequest)
		return
	}
	http.Error(w, operation, http.StatusInternalServerError)
}
