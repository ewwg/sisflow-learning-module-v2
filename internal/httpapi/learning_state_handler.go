package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/sisflow/learning-module/internal/learningstore"
	"github.com/sisflow/learning-module/learning/adaptive"
	"github.com/sisflow/learning-module/learning/mastery"
	"github.com/sisflow/learning-module/learning/rotation"
	"github.com/sisflow/learning-module/learning/skilllevel"
	"github.com/sisflow/learning-module/learning/taskinstance"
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

// TaskRuntimeLauncher enters a published course exercise in the existing
// LearningRuntime and returns its normal learning response. The implementation
// lives in cmd/server so the HTTP API does not own or duplicate Runtime state.
type TaskRuntimeLauncher interface {
	LaunchTask(ctx context.Context, sessionID, courseID, exerciseID, taskInstanceID string) (json.RawMessage, error)
}

type LearningStateHandler struct {
	Repository     LearningStateRepository
	TaskLauncher   TaskRuntimeLauncher
	SkillMappings  []skilllevel.Mapping
	SkillPolicies  []skilllevel.SkillPolicy
	MappingVersion string
	ContentBundles map[string]rotation.ContentBundle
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
	case len(parts) == 3 && parts[0] == "concepts" && parts[2] == "next-evidence":
		h.handleNextEvidence(w, r, sessionID, parts[1])
	case len(parts) == 3 && parts[0] == "concepts" && parts[2] == "next-task":
		h.handleNextTask(w, r, sessionID, parts[1])
	case len(parts) == 1 && parts[0] == "history":
		h.handleHistory(w, r, sessionID)
	case len(parts) == 1 && parts[0] == "skills":
		h.handleSkills(w, r, sessionID)
	default:
		http.NotFound(w, r)
	}
}

type nextEvidenceRequest struct {
	EventID             string                  `json:"event_id"`
	ProgressionMode     mastery.ProgressionMode `json:"progression_mode"`
	Now                 string                  `json:"now,omitempty"`
	StabilityWindowSize int                     `json:"stability_window_size,omitempty"`
}

func (h *LearningStateHandler) handleNextEvidence(w http.ResponseWriter, r *http.Request, sessionID, conceptID string) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	bundle, ok := h.ContentBundles[conceptID]
	if !ok {
		http.NotFound(w, r)
		return
	}
	var req nextEvidenceRequest
	if !decodeLearningJSON(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.EventID) == "" {
		http.Error(w, "event_id is required", http.StatusBadRequest)
		return
	}
	if req.ProgressionMode != mastery.ProgressionReinforce && req.ProgressionMode != mastery.ProgressionAdvance && req.ProgressionMode != mastery.ProgressionChallenge {
		http.Error(w, "progression_mode must be REINFORCE, ADVANCE, or CHALLENGE", http.StatusBadRequest)
		return
	}
	if req.Now == "" {
		req.Now = time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
	}
	result, err := adaptive.SelectNextEvidenceForTraining(r.Context(), adaptive.SelectNextEvidenceRequest{
		Repository: h.Repository, SessionID: sessionID, Bundle: bundle, ConceptID: conceptID,
		ProgressionMode: req.ProgressionMode, Now: req.Now, EventID: req.EventID,
		StabilityWindowSize: req.StabilityWindowSize,
	})
	if err != nil {
		if errors.Is(err, learningstore.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		if errors.Is(err, learningstore.ErrInvalidSession) {
			http.Error(w, "unknown or invalid activity session", http.StatusBadRequest)
			return
		}
		http.Error(w, "select next Evidence", http.StatusInternalServerError)
		return
	}
	writeLearningJSON(w, http.StatusOK, result)
}

type nextTaskRequest struct {
	EventID             string                  `json:"event_id"`
	TaskEventID         string                  `json:"task_event_id"`
	TaskInstanceID      string                  `json:"task_instance_id"`
	Seed                uint64                  `json:"seed"`
	VariantID           string                  `json:"variant_id,omitempty"`
	ProgressionMode     mastery.ProgressionMode `json:"progression_mode"`
	Now                 string                  `json:"now,omitempty"`
	CreatedAt           string                  `json:"created_at,omitempty"`
	StabilityWindowSize int                     `json:"stability_window_size,omitempty"`
}

type taskInstanceHistoryPayload struct {
	SelectionEventID string                    `json:"selection_event_id"`
	CourseID         string                    `json:"course_id"`
	ExerciseID       string                    `json:"exercise_id"`
	TaskInstance     taskinstance.TaskInstance `json:"task_instance"`
}

// handleNextTask completes the selection -> Trainer resolution -> reproducible
// TaskInstance creation path inside the single Go backend.
func (h *LearningStateHandler) handleNextTask(w http.ResponseWriter, r *http.Request, sessionID, conceptID string) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	bundle, ok := h.ContentBundles[conceptID]
	if !ok {
		http.NotFound(w, r)
		return
	}
	var req nextTaskRequest
	if !decodeLearningJSON(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.EventID) == "" || strings.TrimSpace(req.TaskEventID) == "" || strings.TrimSpace(req.TaskInstanceID) == "" {
		http.Error(w, "event_id, task_event_id, and task_instance_id are required", http.StatusBadRequest)
		return
	}
	if req.ProgressionMode != mastery.ProgressionReinforce && req.ProgressionMode != mastery.ProgressionAdvance && req.ProgressionMode != mastery.ProgressionChallenge {
		http.Error(w, "progression_mode must be REINFORCE, ADVANCE, or CHALLENGE", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(req.CreatedAt) == "" {
		http.Error(w, "created_at is required for a reproducible TaskInstance", http.StatusBadRequest)
		return
	}
	if req.Now == "" {
		req.Now = req.CreatedAt
	}
	selection, err := adaptive.SelectNextEvidenceForTraining(r.Context(), adaptive.SelectNextEvidenceRequest{
		Repository: h.Repository, SessionID: sessionID, Bundle: bundle, ConceptID: conceptID,
		ProgressionMode: req.ProgressionMode, Now: req.Now, EventID: req.EventID,
		StabilityWindowSize: req.StabilityWindowSize,
	})
	if err != nil {
		writeLearningStoreError(w, err, "select next Evidence for TaskInstance")
		return
	}
	if selection.Selection.Status != "selected" || selection.Selection.Candidate == nil {
		writeLearningJSON(w, http.StatusOK, map[string]any{"status": selection.Selection.Status, "selection": selection.Selection})
		return
	}
	candidate := selection.Selection.Candidate
	plan := candidate.TrainerPlan
	var selected *rotation.Variant
	if plan.Status == "selected" && plan.Variant != nil {
		selected = plan.Variant
		if req.VariantID != "" && req.VariantID != selected.ID {
			http.Error(w, "variant_id does not match the uniquely eligible Variant", http.StatusUnprocessableEntity)
			return
		}
	} else if plan.Status == "selection_required" {
		if req.VariantID == "" {
			writeLearningJSON(w, http.StatusOK, map[string]any{
				"status": "variant_selection_required", "selection": selection.Selection,
				"eligible_variant_ids": candidate.EligibleVariantIDs,
			})
			return
		}
		for i := range bundle.Variants {
			variant := &bundle.Variants[i]
			if variant.ID == req.VariantID {
				for _, eligibleID := range candidate.EligibleVariantIDs {
					if eligibleID == variant.ID {
						selected = variant
						break
					}
				}
				break
			}
		}
		if selected == nil {
			http.Error(w, "variant_id is not eligible for the selected Evidence and target level", http.StatusUnprocessableEntity)
			return
		}
	} else {
		http.Error(w, "selected Evidence has no resolvable Trainer plan", http.StatusConflict)
		return
	}
	if h.TaskLauncher == nil {
		http.Error(w, "LearningRuntime task launcher is not configured", http.StatusServiceUnavailable)
		return
	}
	courseID, _ := selected.Payload["course_id"].(string)
	exerciseID, _ := selected.Payload["exercise_id"].(string)
	if strings.TrimSpace(courseID) == "" || strings.TrimSpace(exerciseID) == "" {
		http.Error(w, "selected Variant payload must identify course_id and exercise_id", http.StatusUnprocessableEntity)
		return
	}
	instance, err := taskinstance.Create(taskinstance.CreateInput{
		ID: req.TaskInstanceID, Variant: *selected, Seed: req.Seed, CreatedAt: req.CreatedAt,
	})
	if err != nil {
		http.Error(w, "create TaskInstance: "+err.Error(), http.StatusBadRequest)
		return
	}
	occurredAt, err := time.Parse(time.RFC3339Nano, req.CreatedAt)
	if err != nil {
		http.Error(w, "created_at must be a valid RFC3339 date-time", http.StatusBadRequest)
		return
	}
	payload, err := json.Marshal(taskInstanceHistoryPayload{
		SelectionEventID: req.EventID, CourseID: courseID, ExerciseID: exerciseID, TaskInstance: instance,
	})
	if err != nil {
		http.Error(w, "encode TaskInstance History", http.StatusInternalServerError)
		return
	}
	record, err := h.Repository.AppendHistory(r.Context(), sessionID, learningstore.HistoryEvent{
		EventID: req.TaskEventID, EventType: "task_instance_created", OccurredAt: occurredAt,
		ConceptID: conceptID, EvidenceID: candidate.EvidenceID, Payload: payload,
	})
	if err != nil {
		writeLearningStoreError(w, err, "persist TaskInstance History")
		return
	}
	if record.EventType != "task_instance_created" || record.ConceptID != conceptID || record.EvidenceID != candidate.EvidenceID {
		http.Error(w, "task_event_id already exists with a different event", http.StatusConflict)
		return
	}
	var persisted taskInstanceHistoryPayload
	if err := json.Unmarshal(record.Payload, &persisted); err != nil || persisted.SelectionEventID != req.EventID || (persisted.CourseID != "" && persisted.CourseID != courseID) || (persisted.ExerciseID != "" && persisted.ExerciseID != exerciseID) || !reflect.DeepEqual(persisted.TaskInstance, instance) {
		http.Error(w, "task_event_id already exists with a different TaskInstance", http.StatusConflict)
		return
	}
	runtimeResponse, err := h.TaskLauncher.LaunchTask(r.Context(), sessionID, courseID, exerciseID, instance.ID)
	if err != nil {
		http.Error(w, "launch selected exercise in LearningRuntime: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if !json.Valid(runtimeResponse) {
		http.Error(w, "LearningRuntime returned an invalid response", http.StatusInternalServerError)
		return
	}
	writeLearningJSON(w, http.StatusCreated, map[string]any{
		"status": "created", "selection": selection.Selection,
		"course_id": courseID, "exercise_id": exerciseID,
		"variant": selected, "task_instance": instance, "history_record": record,
		"runtime": runtimeResponse,
	})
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
