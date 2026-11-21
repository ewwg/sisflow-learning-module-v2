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
	"github.com/sisflow/learning-module/learning/skilllevel"
)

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
