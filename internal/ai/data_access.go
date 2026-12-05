package ai

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	DataConfidenceRecorded = "recorded"
	DataConfidenceDerived  = "derived"
	DataConfidenceInferred = "inferred"
	maxDataAccessLimit     = 200
)

// DataSource describes a read-only SisFlow source available to the AI core.
// Availability is explicit: an unimplemented source is never silently queried.
type DataSource struct {
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	Subsystem    string   `json:"subsystem"`
	Storage      string   `json:"storage"`
	Filters      []string `json:"supported_filters"`
	DataClass    string   `json:"data_class"`
	Availability string   `json:"availability"`
	MaxBatchSize int      `json:"max_batch_size"`
	Description  string   `json:"description,omitempty"`
}

// DataReadRequest is the stable, provider-neutral read contract for the AI
// Orchestrator. User identity is supplied by the server, not by an LLM/client.
type DataReadRequest struct {
	SourceID   string
	SessionID  string
	CourseID   string
	ExerciseID string
	ConceptID  string
	Query      string
	EventType  string
	From       *time.Time
	To         *time.Time
	Limit      int
	Offset     int
}

type ContextEvidence struct {
	SourceID         string          `json:"source_id"`
	RecordID         string          `json:"record_id"`
	SessionID        string          `json:"session_id,omitempty"`
	EventType        string          `json:"event_type,omitempty"`
	ObservedAt       *time.Time      `json:"observed_at,omitempty"`
	Value            json.RawMessage `json:"value"`
	ConfidenceKind   string          `json:"confidence_kind"`
	DataQualityFlags []string        `json:"data_quality_flags,omitempty"`
}

type DataReadResult struct {
	SourceID    string            `json:"source_id"`
	Records     []ContextEvidence `json:"records"`
	Limit       int               `json:"limit"`
	Offset      int               `json:"offset"`
	Partial     bool              `json:"partial"`
	Warnings    []string          `json:"warnings,omitempty"`
	RetrievedAt time.Time         `json:"retrieved_at"`
}

var ErrDataSourceUnavailable = errors.New("AI data source is unavailable")
var ErrUnknownDataSource = errors.New("unknown AI data source")

// DataAccess is the single read-only gateway for source retrieval. It is safe
// to inject into an Orchestrator or expose through the internal AI API.
type DataAccess struct{ DB *sql.DB }

func DataSources() []DataSource {
	return []DataSource{
		{ID: "answers", Title: "Ответы на упражнения", Subsystem: "learning_runtime", Storage: "telemetry_events + sessions", Filters: []string{"session_id", "course_id", "exercise_id", "from", "to"}, DataClass: "user_content", Availability: "available", MaxBatchSize: maxDataAccessLimit, Description: "Отправленные и оценённые ответы; null в событии оценки не трактуется как отсутствие исходного ответа."},
		{ID: "interactions", Title: "Хронология взаимодействий", Subsystem: "learning_runtime", Storage: "telemetry_events + sessions", Filters: []string{"session_id", "course_id", "exercise_id", "event_type", "from", "to"}, DataClass: "behavioral_activity", Availability: "available", MaxBatchSize: maxDataAccessLimit},
		{ID: "telemetry", Title: "Телеметрия активности", Subsystem: "telemetry", Storage: "telemetry_events + sessions", Filters: []string{"session_id", "course_id", "exercise_id", "event_type", "from", "to"}, DataClass: "behavioral_activity", Availability: "available", MaxBatchSize: maxDataAccessLimit},
		{ID: "sessions", Title: "Сессии обучения", Subsystem: "learning_runtime", Storage: "sessions + telemetry_events", Filters: []string{"session_id", "from", "to"}, DataClass: "activity_history", Availability: "available", MaxBatchSize: maxDataAccessLimit},
		{ID: "learning_history", Title: "Learning History", Subsystem: "learning_state", Storage: "learning_history_events", Filters: []string{"concept_id", "from", "to"}, DataClass: "learning_evidence", Availability: "available", MaxBatchSize: maxDataAccessLimit},
		{ID: "concept_states", Title: "Состояния концепций", Subsystem: "learning_state", Storage: "learning_concept_states", Filters: []string{"concept_id"}, DataClass: "learning_state", Availability: "available", MaxBatchSize: maxDataAccessLimit},
		{ID: "mechanic_states", Title: "Состояния механик", Subsystem: "learning_state", Storage: "learning_concept_mechanic_states", Filters: []string{"concept_id"}, DataClass: "learning_state", Availability: "available", MaxBatchSize: maxDataAccessLimit},
		{ID: "review_states", Title: "Состояния повторения evidence", Subsystem: "learning_state", Storage: "learning_evidence_review_states", Filters: []string{"concept_id"}, DataClass: "learning_state", Availability: "available", MaxBatchSize: maxDataAccessLimit},
		{ID: "knowledge_base", Title: "База знаний SisFlow", Subsystem: "knowledge_base", Storage: "kb_notes + kb_topics + kb_domains", Filters: []string{"query"}, DataClass: "knowledge", Availability: "available", MaxBatchSize: 100, Description: "Читает все заметки владельца, включая private/internal/public; архивные исключены."},
		{ID: "conversation_history", Title: "История диалогов с ИИ", Subsystem: "ai_conversations", Storage: "ai_conversations + ai_conversation_messages", Filters: []string{"query", "from", "to"}, DataClass: "conversation_content", Availability: "available", MaxBatchSize: maxDataAccessLimit},
		{ID: "notifications", Title: "История уведомлений", Subsystem: "notifications", Storage: "notification store", Filters: []string{"from", "to"}, DataClass: "personal_activity", Availability: "not_implemented", MaxBatchSize: 0, Description: "Схема хранилища уведомлений отсутствует в проверенном архиве; источник не читается до проверки схемы."},
		{ID: "journal", Title: "Дневник и рефлексивные записи", Subsystem: "journal", Storage: "browser localStorage", Filters: []string{}, DataClass: "personal_content", Availability: "todo", MaxBatchSize: 0, Description: "Серверного хранилища полного текста пока нет; см. TODO."},
	}
}

func (d *DataAccess) Read(ctx context.Context, userID string, req DataReadRequest) (DataReadResult, error) {
	if d == nil || d.DB == nil {
		return DataReadResult{}, errors.New("AI data access database is not configured")
	}
	userID = strings.TrimSpace(userID)
	if userID == "" {
		userID = defaultContextUserID
	}
	if userID != defaultContextUserID {
		return DataReadResult{}, errors.New("unsupported user scope")
	}
	limit := req.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > maxDataAccessLimit {
		return DataReadResult{}, fmt.Errorf("limit must not exceed %d", maxDataAccessLimit)
	}
	if req.Offset < 0 || req.Offset > 1000000 {
		return DataReadResult{}, errors.New("offset is out of range")
	}
	req.Query = strings.TrimSpace(req.Query)
	result := DataReadResult{SourceID: req.SourceID, Records: []ContextEvidence{}, Limit: limit, Offset: req.Offset, RetrievedAt: time.Now().UTC()}
	var query string
	var args []any
	switch req.SourceID {
	case "answers":
		query = `SELECT jsonb_build_object('record_id',te.id::text,'session_id',te.session_id::text,'event_type',te.event_type,'observed_at',te.created_at,'value',te.payload) FROM public.telemetry_events te JOIN public.sessions s ON s.id=te.session_id WHERE s.session_type='activity' AND s.user_id=$1 AND te.event_type IN ('learning_answer_submitted','learning_answer_evaluated') AND ($2='' OR te.session_id::text=$2) AND ($3='' OR COALESCE(te.payload->>'course_id',te.payload->>'courseId','')=$3) AND ($4='' OR COALESCE(te.payload->>'exercise_id',te.payload->>'exerciseId','')=$4) AND ($5::timestamptz IS NULL OR te.created_at >= $5) AND ($6::timestamptz IS NULL OR te.created_at <= $6) ORDER BY te.created_at DESC,te.id DESC LIMIT $7 OFFSET $8`
		args = []any{userID, req.SessionID, req.CourseID, req.ExerciseID, req.From, req.To, limit, req.Offset}
	case "interactions":
		query = `SELECT jsonb_build_object('record_id',te.id::text,'session_id',te.session_id::text,'event_type',te.event_type,'observed_at',te.created_at,'value',te.payload) FROM public.telemetry_events te JOIN public.sessions s ON s.id=te.session_id WHERE s.session_type='activity' AND s.user_id=$1 AND te.event_type IN ('exercise_interaction','exercise_answer_changed','exercise_response_submitted','photo_choice_response_submitted') AND ($2='' OR te.session_id::text=$2) AND ($3='' OR COALESCE(te.payload->>'course_id',te.payload->>'courseId','')=$3) AND ($4='' OR COALESCE(te.payload->>'exercise_id',te.payload->>'exerciseId','')= $4) AND ($5='' OR te.event_type=$5) AND ($6::timestamptz IS NULL OR te.created_at >= $6) AND ($7::timestamptz IS NULL OR te.created_at <= $7) ORDER BY te.created_at DESC,te.id DESC LIMIT $8 OFFSET $9`
		args = []any{userID, req.SessionID, req.CourseID, req.ExerciseID, req.EventType, req.From, req.To, limit, req.Offset}
	case "telemetry":
		query = `SELECT jsonb_build_object('record_id',te.id::text,'session_id',te.session_id::text,'event_type',te.event_type,'observed_at',te.created_at,'value',te.payload) FROM public.telemetry_events te JOIN public.sessions s ON s.id=te.session_id WHERE s.session_type='activity' AND s.user_id=$1 AND ($2='' OR te.session_id::text=$2) AND ($3='' OR COALESCE(te.payload->>'course_id',te.payload->>'courseId','')=$3) AND ($4='' OR COALESCE(te.payload->>'exercise_id',te.payload->>'exerciseId','')=$4) AND ($5='' OR te.event_type=$5) AND ($6::timestamptz IS NULL OR te.created_at >= $6) AND ($7::timestamptz IS NULL OR te.created_at <= $7) ORDER BY te.created_at DESC,te.id DESC LIMIT $8 OFFSET $9`
		args = []any{userID, req.SessionID, req.CourseID, req.ExerciseID, req.EventType, req.From, req.To, limit, req.Offset}
	case "sessions":
		query = `SELECT jsonb_build_object('record_id',s.id::text,'session_id',s.id::text,'observed_at',COALESCE(MAX(te.created_at),s.started_at),'value',jsonb_build_object('status',s.status,'metadata',COALESCE(s.metadata,'{}'::jsonb),'event_count',COUNT(te.id),'first_event_at',MIN(te.created_at),'last_event_at',MAX(te.created_at))) FROM public.sessions s LEFT JOIN public.telemetry_events te ON te.session_id=s.id WHERE s.session_type='activity' AND s.user_id=$1 AND ($2='' OR s.id::text=$2) GROUP BY s.id,s.status,s.metadata,s.started_at HAVING ($3::timestamptz IS NULL OR COALESCE(MAX(te.created_at),s.started_at) >= $3) AND ($4::timestamptz IS NULL OR COALESCE(MAX(te.created_at),s.started_at) <= $4) ORDER BY MAX(te.created_at) DESC NULLS LAST,s.id DESC LIMIT $5 OFFSET $6`
		args = []any{userID, req.SessionID, req.From, req.To, limit, req.Offset}
	case "learning_history":
		query = `SELECT jsonb_build_object('record_id',event_id,'event_type',event_type,'observed_at',occurred_at,'value',jsonb_build_object('sequence',sequence,'session_id',session_id,'concept_id',concept_id,'evidence_id',evidence_id,'payload',payload)) FROM public.learning_history_events WHERE user_id=$1 AND ($2='' OR COALESCE(concept_id::text,'')=$2) AND ($3::timestamptz IS NULL OR occurred_at >= $3) AND ($4::timestamptz IS NULL OR occurred_at <= $4) ORDER BY sequence DESC LIMIT $5 OFFSET $6`
		args = []any{userID, req.ConceptID, req.From, req.To, limit, req.Offset}
	case "concept_states":
		query = `SELECT jsonb_build_object('record_id',concept_id,'observed_at',updated_at,'value',jsonb_build_object('concept_id',concept_id,'state',state)) FROM public.learning_concept_states WHERE user_id=$1 AND ($2='' OR COALESCE(concept_id::text,'')=$2) ORDER BY updated_at DESC NULLS LAST LIMIT $3 OFFSET $4`
		args = []any{userID, req.ConceptID, limit, req.Offset}
	case "mechanic_states":
		query = `SELECT jsonb_build_object('record_id',concept_id::text||':'||mechanic_id::text,'observed_at',updated_at,'value',jsonb_build_object('concept_id',concept_id,'mechanic_id',mechanic_id,'state',state)) FROM public.learning_concept_mechanic_states WHERE user_id=$1 AND ($2='' OR COALESCE(concept_id::text,'')=$2) ORDER BY updated_at DESC NULLS LAST LIMIT $3 OFFSET $4`
		args = []any{userID, req.ConceptID, limit, req.Offset}
	case "review_states":
		query = `SELECT jsonb_build_object('record_id',concept_id::text||':'||evidence_id::text,'observed_at',updated_at,'value',jsonb_build_object('concept_id',concept_id,'evidence_id',evidence_id,'state',state)) FROM public.learning_evidence_review_states WHERE user_id=$1 AND ($2='' OR COALESCE(concept_id::text,'')=$2) ORDER BY updated_at DESC NULLS LAST LIMIT $3 OFFSET $4`
		args = []any{userID, req.ConceptID, limit, req.Offset}
	case "knowledge_base":
		if req.Query == "" {
			return result, errors.New("query is required for knowledge_base reads")
		}
		query = `SELECT jsonb_build_object('record_id',n.code,'observed_at',n.updated_at,'value',jsonb_build_object('code',n.code,'type',n.type,'title',n.title,'summary',COALESCE(n.summary,''),'body_md',n.body_md,'status',n.status,'visibility',n.visibility,'importance',n.importance,'version',n.version,'topic_code',t.code,'topic_title',t.title,'domain_code',d.code,'domain_title',d.title)) FROM public.kb_notes n JOIN public.kb_topics t ON t.id=n.topic_id JOIN public.kb_domains d ON d.id=t.domain_id WHERE n.archived_at IS NULL AND (n.body_tsv @@ plainto_tsquery('russian',$1) OR n.title ILIKE '%'||$1||'%' OR n.code ILIKE '%'||$1||'%') ORDER BY CASE WHEN n.status='canonical' THEN 0 WHEN n.status='reviewed' THEN 1 ELSE 2 END,n.importance DESC,n.updated_at DESC LIMIT $2 OFFSET $3`
		args = []any{req.Query, minInt(limit, 100), req.Offset}
	case "conversation_history":
		query = `SELECT jsonb_build_object('record_id',m.id::text,'observed_at',m.created_at,'value',jsonb_build_object('conversation_id',c.id::text,'role',c.active_role,'message_role',m.role,'content',m.content,'metadata',m.metadata)) FROM public.ai_conversation_messages m JOIN public.ai_conversations c ON c.id=m.conversation_id WHERE c.user_id=$1 AND m.role IN ('user','assistant') AND ($2='' OR m.content ILIKE '%'||$2||'%') AND ($3::timestamptz IS NULL OR m.created_at >= $3) AND ($4::timestamptz IS NULL OR m.created_at <= $4) ORDER BY m.created_at DESC,m.id DESC LIMIT $5 OFFSET $6`
		args = []any{userID, req.Query, req.From, req.To, limit, req.Offset}
	default:
		for _, source := range DataSources() {
			if source.ID == req.SourceID {
				return result, fmt.Errorf("%w: %s (%s)", ErrDataSourceUnavailable, req.SourceID, source.Availability)
			}
		}
		return result, fmt.Errorf("%w: %s", ErrUnknownDataSource, req.SourceID)
	}
	rows, err := d.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return result, fmt.Errorf("read AI source %s: %w", req.SourceID, err)
	}
	defer rows.Close()
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return result, err
		}
		var envelope struct {
			RecordID   string          `json:"record_id"`
			SessionID  string          `json:"session_id"`
			EventType  string          `json:"event_type"`
			ObservedAt *time.Time      `json:"observed_at"`
			Value      json.RawMessage `json:"value"`
		}
		if err := json.Unmarshal(raw, &envelope); err != nil {
			return result, fmt.Errorf("decode AI source %s record: %w", req.SourceID, err)
		}
		if len(envelope.Value) == 0 {
			envelope.Value = json.RawMessage(`null`)
		}
		result.Records = append(result.Records, ContextEvidence{SourceID: req.SourceID, RecordID: envelope.RecordID, SessionID: envelope.SessionID, EventType: envelope.EventType, ObservedAt: envelope.ObservedAt, Value: envelope.Value, ConfidenceKind: DataConfidenceRecorded})
	}
	if err := rows.Err(); err != nil {
		return result, err
	}
	result.Partial = len(result.Records) == limit
	if result.Partial {
		result.Warnings = append(result.Warnings, "Результат ограничен limit; для продолжения используйте offset.")
	}
	return result, nil
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// DataReader is the interface consumed by the AI Orchestrator. Implementations
// must be read-only and enforce the server-resolved user scope.
type DataReader interface {
	Read(context.Context, string, DataReadRequest) (DataReadResult, error)
}
