package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/sisflow/learning-module/internal/learningstore"
	"github.com/sisflow/learning-module/learning/mastery"
	"github.com/sisflow/learning-module/learning/rotation"
	"github.com/sisflow/learning-module/learning/skilllevel"
)

type taskLauncherStub struct {
	calls      int
	sessionID  string
	courseID   string
	exerciseID string
	taskID     string
}

func (s *taskLauncherStub) LaunchTask(_ context.Context, sessionID, courseID, exerciseID, taskID string) (json.RawMessage, error) {
	s.calls++
	s.sessionID, s.courseID, s.exerciseID, s.taskID = sessionID, courseID, exerciseID, taskID
	return json.RawMessage(`{"unit":{"id":"u-q-a-line"},"state":"active"}`), nil
}

type learningStateRepoStub struct {
	concept     json.RawMessage
	review      json.RawMessage
	history     []learningstore.HistoryRecord
	lastSession string
}

func (s *learningStateRepoStub) SaveConceptState(_ context.Context, sessionID, _ string, state json.RawMessage, _ time.Time) error {
	s.lastSession = sessionID
	s.concept = state
	return nil
}
func (s *learningStateRepoStub) GetConceptState(_ context.Context, sessionID, _ string) (json.RawMessage, error) {
	s.lastSession = sessionID
	if s.concept == nil {
		return nil, learningstore.ErrNotFound
	}
	return s.concept, nil
}
func (s *learningStateRepoStub) SaveMechanicState(_ context.Context, sessionID, _, _ string, _ json.RawMessage, _ time.Time) error {
	s.lastSession = sessionID
	return nil
}
func (s *learningStateRepoStub) GetMechanicState(_ context.Context, sessionID, _, _ string) (json.RawMessage, error) {
	s.lastSession = sessionID
	return json.RawMessage(`{"status":"COVERED"}`), nil
}
func (s *learningStateRepoStub) SaveReviewState(_ context.Context, sessionID, _, _ string, state json.RawMessage, _ time.Time) error {
	s.lastSession = sessionID
	s.review = state
	return nil
}
func (s *learningStateRepoStub) GetReviewState(_ context.Context, sessionID, _, _ string) (json.RawMessage, error) {
	s.lastSession = sessionID
	if s.review == nil {
		return nil, learningstore.ErrNotFound
	}
	return s.review, nil
}
func (s *learningStateRepoStub) AppendHistory(_ context.Context, sessionID string, event learningstore.HistoryEvent) (learningstore.HistoryRecord, error) {
	s.lastSession = sessionID
	for _, existing := range s.history {
		if existing.EventID == event.EventID {
			return existing, nil
		}
	}
	record := learningstore.HistoryRecord{HistoryEvent: event, Sequence: int64(len(s.history) + 1)}
	s.history = append(s.history, record)
	return record, nil
}
func (s *learningStateRepoStub) ListHistory(_ context.Context, sessionID string, _ int64, _ int) ([]learningstore.HistoryRecord, error) {
	s.lastSession = sessionID
	return s.history, nil
}

func TestLearningStateHandlerRequiresActivitySessionHeader(t *testing.T) {
	h := &LearningStateHandler{Repository: &learningStateRepoStub{}}
	r := httptest.NewRequest(http.MethodGet, "/api/v1/learning-state/concepts/c1", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestLearningStateHandlerSavesAndReadsConceptState(t *testing.T) {
	repo := &learningStateRepoStub{}
	h := &LearningStateHandler{Repository: repo}
	post := httptest.NewRequest(http.MethodPut, "/api/v1/learning-state/concepts/c1", strings.NewReader(`{"state":{"level":2}}`))
	post.Header.Set("X-Session-Id", "activity-1")
	postW := httptest.NewRecorder()
	h.ServeHTTP(postW, post)
	if postW.Code != http.StatusOK {
		t.Fatalf("PUT status = %d, body=%s", postW.Code, postW.Body.String())
	}
	if repo.lastSession != "activity-1" {
		t.Fatalf("session = %q", repo.lastSession)
	}

	get := httptest.NewRequest(http.MethodGet, "/api/v1/learning-state/concepts/c1", nil)
	get.Header.Set("X-Session-Id", "activity-2")
	getW := httptest.NewRecorder()
	h.ServeHTTP(getW, get)
	if getW.Code != http.StatusOK {
		t.Fatalf("GET status = %d, body=%s", getW.Code, getW.Body.String())
	}
	if !strings.Contains(getW.Body.String(), `"level":2`) {
		t.Fatalf("unexpected body: %s", getW.Body.String())
	}
}

func TestLearningStateHandlerRejectsNonObjectState(t *testing.T) {
	h := &LearningStateHandler{Repository: &learningStateRepoStub{}}
	r := httptest.NewRequest(http.MethodPost, "/api/v1/learning-state/concepts/c1", strings.NewReader(`{"state":[]}`))
	r.Header.Set("X-Session-Id", "activity-1")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestLearningStateHandlerHistoryRoundTrip(t *testing.T) {
	repo := &learningStateRepoStub{}
	h := &LearningStateHandler{Repository: repo}
	post := httptest.NewRequest(http.MethodPost, "/api/v1/learning-state/history", strings.NewReader(`{"event_id":"evt-1","event_type":"evidence_selected","payload":{"mode":"reinforce"}}`))
	post.Header.Set("X-Session-Id", "activity-1")
	postW := httptest.NewRecorder()
	h.ServeHTTP(postW, post)
	if postW.Code != http.StatusCreated {
		t.Fatalf("POST status = %d, body=%s", postW.Code, postW.Body.String())
	}
	if !strings.Contains(postW.Body.String(), `"sequence":1`) {
		t.Fatalf("unexpected response: %s", postW.Body.String())
	}

	get := httptest.NewRequest(http.MethodGet, "/api/v1/learning-state/history?after_sequence=0&limit=10", nil)
	get.Header.Set("X-Session-Id", "activity-2")
	getW := httptest.NewRecorder()
	h.ServeHTTP(getW, get)
	if getW.Code != http.StatusOK {
		t.Fatalf("GET status = %d", getW.Code)
	}
	if !strings.Contains(getW.Body.String(), `"event_type":"evidence_selected"`) {
		t.Fatalf("unexpected response: %s", getW.Body.String())
	}
}

func TestLearningStateHandlerMapsMissingStateTo404(t *testing.T) {
	h := &LearningStateHandler{Repository: &learningStateRepoStub{}}
	r := httptest.NewRequest(http.MethodGet, "/api/v1/learning-state/concepts/missing", nil)
	r.Header.Set("X-Session-Id", "activity-1")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d", w.Code)
	}
}

func TestLearningStateHandlerReadsMechanicState(t *testing.T) {
	repo := &learningStateRepoStub{}
	h := &LearningStateHandler{Repository: repo}
	r := httptest.NewRequest(http.MethodGet, "/api/v1/learning-state/concepts/c1/mechanics/m1", nil)
	r.Header.Set("X-Session-Id", "activity-1")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"status":"COVERED"`) {
		t.Fatalf("GET status = %d, body=%s", w.Code, w.Body.String())
	}
}

func TestLearningStateHandlerProjectsSkillLevelFromConceptState(t *testing.T) {
	repo := &learningStateRepoStub{concept: json.RawMessage(`{"concept_id":"skirt_silhouette_identification","level":2,"closure_status":"open"}`)}
	h := &LearningStateHandler{Repository: repo, SkillMappings: []skilllevel.Mapping{{
		ConceptID: "skirt_silhouette_identification", SkillID: "188", SkillCode: "silhouette_differentiation", Role: "primary", Weight: 1, Required: true,
	}}, SkillPolicies: []skilllevel.SkillPolicy{{SkillID: "188", SkillCode: "silhouette_differentiation", Version: "1.0.0", Aggregation: skilllevel.AggregateMinimum}}, MappingVersion: "2.0.0"}
	r := httptest.NewRequest(http.MethodGet, "/api/v1/learning-state/skills", nil)
	r.Header.Set("X-Session-Id", "activity-1")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", w.Code, w.Body.String())
	}
	for _, want := range []string{`"skill_id":"188"`, `"skill_code":"silhouette_differentiation"`, `"level":2`, `"status":"developing"`} {
		if !strings.Contains(w.Body.String(), want) {
			t.Fatalf("response missing %s: %s", want, w.Body.String())
		}
	}
	if repo.lastSession != "activity-1" {
		t.Fatalf("repository session = %q", repo.lastSession)
	}
}

func TestLearningStateHandlerReturnsNotAssessedForMissingConceptState(t *testing.T) {
	h := &LearningStateHandler{Repository: &learningStateRepoStub{}, SkillMappings: []skilllevel.Mapping{{
		ConceptID: "skirt_silhouette_identification", SkillID: "188", SkillCode: "silhouette_differentiation", Role: "primary", Weight: 1, Required: true,
	}}, SkillPolicies: []skilllevel.SkillPolicy{{SkillID: "188", SkillCode: "silhouette_differentiation", Version: "1.0.0", Aggregation: skilllevel.AggregateMinimum}}, MappingVersion: "2.0.0"}
	r := httptest.NewRequest(http.MethodGet, "/api/v1/learning-state/skills", nil)
	r.Header.Set("X-Session-Id", "activity-1")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"status":"not_assessed"`) {
		t.Fatalf("status = %d, body=%s", w.Code, w.Body.String())
	}
}

func TestLearningStateHandlerSelectsNextEvidenceAndPersistsHistory(t *testing.T) {
	state := json.RawMessage(`{"concept_id":"c1","evidence_states":[{"concept_id":"c1","evidence_id":"e1","status":"unverified","level":0,"stability_observations":[]}]}`)
	repo := &learningStateRepoStub{concept: state}
	bundle := rotation.ContentBundle{
		Concepts:     []mastery.Concept{{ID: "c1", Title: "Concept", Definition: mastery.ConceptDefinition{Evidence: []mastery.EvidenceDefinition{{ID: "e1"}}, SuitableMechanics: []string{"m1"}}}},
		Capabilities: []rotation.MechanicCapability{{MechanicID: "m1", EvidenceID: "e1", MaxLevel: 1}},
		Variants:     []rotation.Variant{{ID: "v1", ConceptID: "c1", MechanicID: "m1", TargetEvidence: "e1", TargetLevel: 1, Version: "1.0", Status: "published"}},
	}
	h := &LearningStateHandler{Repository: repo, ContentBundles: map[string]rotation.ContentBundle{"c1": bundle}}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/learning-state/concepts/c1/next-evidence", strings.NewReader(`{"event_id":"select-1","progression_mode":"REINFORCE","now":"2026-11-20T10:00:00.000Z","created_at":"2026-11-20T10:00:00.000Z"}`))
	req.Header.Set("X-Session-Id", "activity-1")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"status":"selected"`) || !strings.Contains(w.Body.String(), `"event_type":"evidence_selected"`) {
		t.Fatalf("unexpected selection response: %s", w.Body.String())
	}
	if len(repo.history) != 1 || repo.history[0].EvidenceID != "e1" {
		t.Fatalf("selection was not persisted: %#v", repo.history)
	}
}

func TestLearningStateHandlerPersistsEvidenceSelectionAndPreservesVariantChoice(t *testing.T) {
	state := json.RawMessage(`{"concept_id":"c1","evidence_states":[{"concept_id":"c1","evidence_id":"e1","status":"unverified","level":0,"stability_observations":[]}]}`)
	repo := &learningStateRepoStub{concept: state}
	bundle := rotation.ContentBundle{
		Concepts:     []mastery.Concept{{ID: "c1", Title: "Concept", Definition: mastery.ConceptDefinition{Evidence: []mastery.EvidenceDefinition{{ID: "e1"}}, SuitableMechanics: []string{"m1"}}}},
		Capabilities: []rotation.MechanicCapability{{MechanicID: "m1", EvidenceID: "e1", MaxLevel: 1}},
		Variants:     []rotation.Variant{{ID: "v1", ConceptID: "c1", MechanicID: "m1", TargetEvidence: "e1", TargetLevel: 1, Version: "1.0", Status: "published"}, {ID: "v2", ConceptID: "c1", MechanicID: "m1", TargetEvidence: "e1", TargetLevel: 1, Version: "1.0", Status: "published"}},
	}
	h := &LearningStateHandler{Repository: repo, ContentBundles: map[string]rotation.ContentBundle{"c1": bundle}}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/learning-state/concepts/c1/next-evidence", strings.NewReader(`{"event_id":"select-ambiguous","progression_mode":"REINFORCE","now":"2026-11-20T10:00:00.000Z","created_at":"2026-11-20T10:00:00.000Z"}`))
	req.Header.Set("X-Session-Id", "activity-1")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"status":"selected"`) {
		t.Fatalf("unexpected response: status=%d body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"trainer_plan":{"status":"selection_required"`) {
		t.Fatalf("Trainer choice was not preserved: %s", w.Body.String())
	}
	if len(repo.history) != 1 || repo.history[0].EvidenceID != "e1" {
		t.Fatalf("selected Evidence must be recorded even when Variant choice remains explicit: %#v", repo.history)
	}
}

func TestLearningStateHandlerCreatesAndPersistsReproducibleTaskInstance(t *testing.T) {
	state := json.RawMessage(`{"concept_id":"c1","evidence_states":[{"concept_id":"c1","evidence_id":"e1","status":"unverified","level":0,"stability_observations":[]}]}`)
	repo := &learningStateRepoStub{concept: state}
	bundle := rotation.ContentBundle{
		Concepts:     []mastery.Concept{{ID: "c1", Title: "Concept", Definition: mastery.ConceptDefinition{Evidence: []mastery.EvidenceDefinition{{ID: "e1"}}, SuitableMechanics: []string{"m1"}}}},
		Capabilities: []rotation.MechanicCapability{{MechanicID: "m1", EvidenceID: "e1", MaxLevel: 1}},
		Variants:     []rotation.Variant{{ID: "v1", ConceptID: "c1", MechanicID: "m1", TargetEvidence: "e1", TargetLevel: 1, Difficulty: 1, Version: "1.0.0", Status: "published", Payload: map[string]any{"course_id": "skirt-silhouette-mvp", "exercise_id": "ex-a-line"}}},
	}
	launcher := &taskLauncherStub{}
	h := &LearningStateHandler{Repository: repo, TaskLauncher: launcher, ContentBundles: map[string]rotation.ContentBundle{"c1": bundle}}
	body := `{"event_id":"select-task-1","task_event_id":"task-event-1","task_instance_id":"task-1","seed":12345,"progression_mode":"REINFORCE","now":"2026-11-20T10:00:00.000Z","created_at":"2026-11-20T10:00:00.000Z"}`
	request := httptest.NewRequest(http.MethodPost, "/api/v1/learning-state/concepts/c1/next-task", strings.NewReader(body))
	request.Header.Set("X-Session-Id", "activity-1")
	response := httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
	for _, expected := range []string{`"status":"created"`, `"variant":{"id":"v1"`, `"variant_id":"v1"`, `"variant_version":"1.0.0"`, `"seed":12345`, `"event_type":"task_instance_created"`, `"runtime":{"unit":{"id":"u-q-a-line"}`} {
		if !strings.Contains(response.Body.String(), expected) {
			t.Fatalf("response missing %s: %s", expected, response.Body.String())
		}
	}
	if len(repo.history) != 2 || repo.history[0].EventType != "evidence_selected" || repo.history[1].EventType != "task_instance_created" {
		t.Fatalf("expected selection and TaskInstance History, got %#v", repo.history)
	}
	if launcher.calls != 1 || launcher.sessionID != "activity-1" || launcher.courseID != "skirt-silhouette-mvp" || launcher.exerciseID != "ex-a-line" || launcher.taskID != "task-1" {
		t.Fatalf("TaskInstance was not launched through LearningRuntime: %#v", launcher)
	}
	// A retry with identical identifiers and inputs must reuse the same two
	// History records rather than append duplicate events.
	retry := httptest.NewRequest(http.MethodPost, "/api/v1/learning-state/concepts/c1/next-task", strings.NewReader(body))
	retry.Header.Set("X-Session-Id", "activity-1")
	retryResponse := httptest.NewRecorder()
	h.ServeHTTP(retryResponse, retry)
	if retryResponse.Code != http.StatusCreated {
		t.Fatalf("retry status=%d body=%s", retryResponse.Code, retryResponse.Body.String())
	}
	if len(repo.history) != 2 {
		t.Fatalf("retry appended duplicate History: %d records", len(repo.history))
	}
}

func TestLearningStateHandlerRequiresExplicitVariantWhenTrainerHasMultipleChoices(t *testing.T) {
	state := json.RawMessage(`{"concept_id":"c1","evidence_states":[{"concept_id":"c1","evidence_id":"e1","status":"unverified","level":0,"stability_observations":[]}]}`)
	repo := &learningStateRepoStub{concept: state}
	bundle := rotation.ContentBundle{
		Concepts:     []mastery.Concept{{ID: "c1", Title: "Concept", Definition: mastery.ConceptDefinition{Evidence: []mastery.EvidenceDefinition{{ID: "e1"}}, SuitableMechanics: []string{"m1"}}}},
		Capabilities: []rotation.MechanicCapability{{MechanicID: "m1", EvidenceID: "e1", MaxLevel: 1}},
		Variants: []rotation.Variant{
			{ID: "v1", ConceptID: "c1", MechanicID: "m1", TargetEvidence: "e1", TargetLevel: 1, Difficulty: 1, Version: "1.0.0", Status: "published", Payload: map[string]any{"course_id": "skirt-silhouette-mvp", "exercise_id": "ex-a-line"}},
			{ID: "v2", ConceptID: "c1", MechanicID: "m1", TargetEvidence: "e1", TargetLevel: 1, Difficulty: 1, Version: "1.0.0", Status: "published", Payload: map[string]any{"course_id": "skirt-silhouette-mvp", "exercise_id": "ex-a-line"}},
		},
	}
	launcher := &taskLauncherStub{}
	h := &LearningStateHandler{Repository: repo, TaskLauncher: launcher, ContentBundles: map[string]rotation.ContentBundle{"c1": bundle}}
	body := `{"event_id":"select-task-2","task_event_id":"task-event-2","task_instance_id":"task-2","seed":7,"progression_mode":"REINFORCE","now":"2026-11-20T10:00:00Z","created_at":"2026-11-20T10:00:00Z"}`
	request := httptest.NewRequest(http.MethodPost, "/api/v1/learning-state/concepts/c1/next-task", strings.NewReader(body))
	request.Header.Set("X-Session-Id", "activity-1")
	response := httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"status":"variant_selection_required"`) {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
	if len(repo.history) != 1 || repo.history[0].EventType != "evidence_selected" {
		t.Fatalf("Evidence selection should be persisted before explicit Variant choice: %#v", repo.history)
	}

	chosenBody := strings.TrimSuffix(body, "}") + `,"variant_id":"v2"}`
	chosen := httptest.NewRequest(http.MethodPost, "/api/v1/learning-state/concepts/c1/next-task", strings.NewReader(chosenBody))
	chosen.Header.Set("X-Session-Id", "activity-1")
	chosenResponse := httptest.NewRecorder()
	h.ServeHTTP(chosenResponse, chosen)
	if chosenResponse.Code != http.StatusCreated || !strings.Contains(chosenResponse.Body.String(), `"variant_id":"v2"`) {
		t.Fatalf("explicit Variant selection failed: status=%d body=%s", chosenResponse.Code, chosenResponse.Body.String())
	}
	if len(repo.history) != 2 {
		t.Fatalf("expected one selection and one TaskInstance event, got %d", len(repo.history))
	}
	if launcher.calls != 1 || launcher.taskID != "task-2" || launcher.exerciseID != "ex-a-line" {
		t.Fatalf("explicitly selected Variant was not launched: %#v", launcher)
	}
}
