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

var ErrConversationNotFound = errors.New("AI conversation not found")

type Conversation struct {
	ID            string          `json:"id"`
	UserID        string          `json:"user_id"`
	Role          string          `json:"role"`
	Title         string          `json:"title"`
	State         json.RawMessage `json:"state"`
	Summary       string          `json:"summary"`
	Status        string          `json:"status"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
	LastMessageAt *time.Time      `json:"last_message_at,omitempty"`
}

type StoredMessage struct {
	ID        int64     `json:"id"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type ConversationStore struct{ DB *sql.DB }

func (s *ConversationStore) Create(ctx context.Context, userID, role string) (Conversation, error) {
	if s == nil || s.DB == nil {
		return Conversation{}, errors.New("conversation store database is unavailable")
	}
	userID = strings.TrimSpace(userID)
	if userID == "" {
		userID = defaultContextUserID
	}
	role = normalizeRole(role)
	var c Conversation
	err := s.DB.QueryRowContext(ctx, `INSERT INTO public.ai_conversations(user_id,active_role) VALUES($1,$2)
        RETURNING id::text,user_id,active_role,title,state,summary,status,created_at,updated_at,last_message_at`, userID, role).
		Scan(&c.ID, &c.UserID, &c.Role, &c.Title, &c.State, &c.Summary, &c.Status, &c.CreatedAt, &c.UpdatedAt, &c.LastMessageAt)
	if err != nil {
		return Conversation{}, fmt.Errorf("create AI conversation: %w", err)
	}
	return c, nil
}

func (s *ConversationStore) Get(ctx context.Context, userID, id string) (Conversation, error) {
	if s == nil || s.DB == nil {
		return Conversation{}, errors.New("conversation store database is unavailable")
	}
	var c Conversation
	err := s.DB.QueryRowContext(ctx, `SELECT id::text,user_id,active_role,title,state,summary,status,created_at,updated_at,last_message_at
        FROM public.ai_conversations WHERE id=$1::uuid AND user_id=$2`, id, userID).
		Scan(&c.ID, &c.UserID, &c.Role, &c.Title, &c.State, &c.Summary, &c.Status, &c.CreatedAt, &c.UpdatedAt, &c.LastMessageAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Conversation{}, ErrConversationNotFound
	}
	if err != nil {
		return Conversation{}, fmt.Errorf("get AI conversation: %w", err)
	}
	return c, nil
}

func (s *ConversationStore) List(ctx context.Context, userID string, limit int) ([]Conversation, error) {
	if s == nil || s.DB == nil {
		return nil, errors.New("conversation store database is unavailable")
	}
	if limit < 1 || limit > 100 {
		limit = 30
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT id::text,user_id,active_role,title,state,summary,status,created_at,updated_at,last_message_at
        FROM public.ai_conversations WHERE user_id=$1 AND status='active' ORDER BY updated_at DESC LIMIT $2`, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("list AI conversations: %w", err)
	}
	defer rows.Close()
	out := []Conversation{}
	for rows.Next() {
		var c Conversation
		if err := rows.Scan(&c.ID, &c.UserID, &c.Role, &c.Title, &c.State, &c.Summary, &c.Status, &c.CreatedAt, &c.UpdatedAt, &c.LastMessageAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *ConversationStore) Append(ctx context.Context, conversationID, role, content string, metadata map[string]any) (StoredMessage, error) {
	if s == nil || s.DB == nil {
		return StoredMessage{}, errors.New("conversation store database is unavailable")
	}
	if role != "user" && role != "assistant" && role != "system" {
		return StoredMessage{}, errors.New("invalid message role")
	}
	raw, _ := json.Marshal(metadata)
	var m StoredMessage
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return m, err
	}
	defer tx.Rollback()
	err = tx.QueryRowContext(ctx, `INSERT INTO public.ai_conversation_messages(conversation_id,role,content,metadata,token_estimate)
        VALUES($1::uuid,$2,$3,$4::jsonb,$5) RETURNING id,role,content,created_at`, conversationID, role, content, string(raw), estimateTokens(content)).Scan(&m.ID, &m.Role, &m.Content, &m.CreatedAt)
	if err != nil {
		return m, fmt.Errorf("append AI message: %w", err)
	}
	_, err = tx.ExecContext(ctx, `UPDATE public.ai_conversations SET updated_at=now(),last_message_at=now(),
        title=CASE WHEN title='Новый диалог' AND $2 IN ('user','assistant') THEN LEFT($3,72) ELSE title END WHERE id=$1::uuid`, conversationID, role, content)
	if err != nil {
		return m, err
	}
	if err = tx.Commit(); err != nil {
		return m, err
	}
	return m, nil
}

func (s *ConversationStore) History(ctx context.Context, conversationID string, limit int) ([]Message, error) {
	if limit < 1 || limit > 100 {
		limit = 30
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT id,role,content FROM (SELECT id,role,content,created_at FROM public.ai_conversation_messages
        WHERE conversation_id=$1::uuid AND role IN ('user','assistant') ORDER BY created_at DESC,id DESC LIMIT $2) q ORDER BY created_at,id`, conversationID, limit)
	if err != nil {
		return nil, fmt.Errorf("load AI conversation history: %w", err)
	}
	defer rows.Close()
	out := []Message{}
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.Role, &m.Content); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func normalizeRole(role string) string {
	return string(NewRoleEngine().Resolve(role, string(RoleCurator)).ID)
}
func estimateTokens(s string) int { return (len([]rune(s)) + 3) / 4 }

func (s *ConversationStore) HistoryForUser(ctx context.Context, userID, conversationID string, limit int) ([]Message, error) {
	if _, err := s.Get(ctx, userID, conversationID); err != nil {
		return nil, err
	}
	return s.History(ctx, conversationID, limit)
}

func (s *ConversationStore) SetRole(ctx context.Context, userID, conversationID, role string) (string, error) {
	role = normalizeRole(role)
	var active string
	err := s.DB.QueryRowContext(ctx, `UPDATE public.ai_conversations SET active_role=$3,updated_at=now() WHERE id=$1::uuid AND user_id=$2 RETURNING active_role`, conversationID, userID, role).Scan(&active)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrConversationNotFound
	}
	if err != nil {
		return "", fmt.Errorf("update AI conversation role: %w", err)
	}
	return active, nil
}

// ConversationMessageMatch is a semantically relevant message from this user's
// previous conversation history.
type ConversationMessageMatch struct {
	ConversationID string    `json:"conversation_id"`
	ActiveRole     string    `json:"active_role"`
	Role           string    `json:"role"`
	Content        string    `json:"content"`
	CreatedAt      time.Time `json:"created_at"`
	Similarity     float64   `json:"similarity"`
}

type ConversationEmbeddingCandidate struct {
	MessageID int64  `json:"message_id"`
	Content   string `json:"content"`
}

// IndexEmbedding stores the vector representation of a persisted conversation
// message. Raw message content remains in ai_conversation_messages.
func (s *ConversationStore) IndexEmbedding(ctx context.Context, messageID int64, embedding []float64, model string) error {
	if s == nil || s.DB == nil {
		return errors.New("conversation store database is unavailable")
	}
	if messageID <= 0 || len(embedding) != 1536 || strings.TrimSpace(model) == "" {
		return errors.New("valid message id, 1536-dimensional embedding and model are required")
	}
	_, err := s.DB.ExecContext(ctx, `
		INSERT INTO public.ai_conversation_message_embeddings(message_id,embedding,embedding_model)
		VALUES($1,$2::vector,$3)
		ON CONFLICT(message_id) DO UPDATE
		SET embedding=EXCLUDED.embedding,embedding_model=EXCLUDED.embedding_model,created_at=now()`,
		messageID, vectorLiteral(embedding), model)
	if err != nil {
		return fmt.Errorf("index AI conversation message: %w", err)
	}
	return nil
}

// SearchSimilarMessages retrieves semantically related messages across this
// user's conversations, excluding the message currently being indexed.
func (s *ConversationStore) SearchSimilarMessages(ctx context.Context, userID string, embedding []float64, excludeMessageID int64, limit int) ([]ConversationMessageMatch, error) {
	return s.searchSimilarMessages(ctx, userID, embedding, excludeMessageID, "", limit)
}

// SearchSimilarMessagesExcludingConversation retrieves relevant messages from
// the user's other conversations. The active role is returned as provenance,
// but retrieval is intentionally shared across roles.
func (s *ConversationStore) SearchSimilarMessagesExcludingConversation(ctx context.Context, userID string, embedding []float64, excludeMessageID int64, excludeConversationID string, limit int) ([]ConversationMessageMatch, error) {
	return s.searchSimilarMessages(ctx, userID, embedding, excludeMessageID, strings.TrimSpace(excludeConversationID), limit)
}

func (s *ConversationStore) searchSimilarMessages(ctx context.Context, userID string, embedding []float64, excludeMessageID int64, excludeConversationID string, limit int) ([]ConversationMessageMatch, error) {
	if s == nil || s.DB == nil {
		return nil, errors.New("conversation store database is unavailable")
	}
	if len(embedding) != 1536 {
		return nil, errors.New("conversation search requires a 1536-dimensional embedding")
	}
	if limit < 1 || limit > 20 {
		limit = 5
	}
	rows, err := s.DB.QueryContext(ctx, `
		SELECT c.id::text,c.active_role,m.role,m.content,m.created_at,
		       (1-(e.embedding <=> $2::vector))::double precision AS similarity
		FROM public.ai_conversation_message_embeddings e
		JOIN public.ai_conversation_messages m ON m.id=e.message_id
		JOIN public.ai_conversations c ON c.id=m.conversation_id
		WHERE c.user_id=$1
		  AND m.role IN ('user','assistant')
		  AND m.id<>$3
		  AND (NULLIF($5,'') IS NULL OR c.id<>NULLIF($5,'')::uuid)
		  AND (1-(e.embedding <=> $2::vector)) >= 0.65
		ORDER BY e.embedding <=> $2::vector
		LIMIT $4`,
		userID, vectorLiteral(embedding), excludeMessageID, limit, excludeConversationID)
	if err != nil {
		return nil, fmt.Errorf("search semantic AI conversation history: %w", err)
	}
	defer rows.Close()
	out := make([]ConversationMessageMatch, 0, limit)
	for rows.Next() {
		var item ConversationMessageMatch
		if err := rows.Scan(&item.ConversationID, &item.ActiveRole, &item.Role, &item.Content, &item.CreatedAt, &item.Similarity); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

// MessagesNeedingEmbedding returns a bounded page of conversation messages
// that have no vector or were indexed with a different embedding model.
func (s *ConversationStore) MessagesNeedingEmbedding(ctx context.Context, userID, model string, afterID int64, limit int) ([]ConversationEmbeddingCandidate, error) {
	if s == nil || s.DB == nil {
		return nil, errors.New("conversation store database is unavailable")
	}
	if strings.TrimSpace(model) == "" {
		return nil, errors.New("embedding model is required")
	}
	if afterID < 0 {
		return nil, errors.New("after_id cannot be negative")
	}
	if limit < 1 || limit > 50 {
		limit = 10
	}
	rows, err := s.DB.QueryContext(ctx, `
		SELECT m.id,m.content
		FROM public.ai_conversation_messages m
		JOIN public.ai_conversations c ON c.id=m.conversation_id
		LEFT JOIN public.ai_conversation_message_embeddings e ON e.message_id=m.id
		WHERE c.user_id=$1
		  AND m.role IN ('user','assistant')
		  AND m.id>$2
		  AND (e.message_id IS NULL OR e.embedding_model IS DISTINCT FROM $3)
		ORDER BY m.id
		LIMIT $4`, userID, afterID, model, limit)
	if err != nil {
		return nil, fmt.Errorf("list conversation messages needing embeddings: %w", err)
	}
	defer rows.Close()
	items := make([]ConversationEmbeddingCandidate, 0, limit)
	for rows.Next() {
		var item ConversationEmbeddingCandidate
		if err := rows.Scan(&item.MessageID, &item.Content); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *ConversationStore) CountMessagesNeedingEmbedding(ctx context.Context, userID, model string) (int, error) {
	if s == nil || s.DB == nil {
		return 0, errors.New("conversation store database is unavailable")
	}
	if strings.TrimSpace(model) == "" {
		return 0, errors.New("embedding model is required")
	}
	var count int
	err := s.DB.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM public.ai_conversation_messages m
		JOIN public.ai_conversations c ON c.id=m.conversation_id
		LEFT JOIN public.ai_conversation_message_embeddings e ON e.message_id=m.id
		WHERE c.user_id=$1
		  AND m.role IN ('user','assistant')
		  AND (e.message_id IS NULL OR e.embedding_model IS DISTINCT FROM $2)`, userID, model).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count conversation messages needing embeddings: %w", err)
	}
	return count, nil
}
