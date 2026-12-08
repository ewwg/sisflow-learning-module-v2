package ai

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/sisflow/learning-module/notifications"
)

const (
	defaultOwnerInitiationInterval = 6 * time.Hour
	defaultOwnerInitiationCooldown = 24 * time.Hour
	ownerInitiationUserID          = "local-user"
)

type OwnerInitiationDecision struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
	Topic    string `json:"topic,omitempty"`
}

// OwnerInitiationWorker lets the Owner role independently decide whether a
// new conversation is warranted. It reuses the normal AI service, context,
// conversation, memory and notification stores.
type OwnerInitiationWorker struct {
	DB            *sql.DB
	Service       *Service
	Context       *ContextBuilder
	Conversations *ConversationStore
	Memories      *MemoryStore
	Notifications notifications.Service
	Prompts       *PromptStore
	Interval      time.Duration
	Cooldown      time.Duration
}

func NewOwnerInitiationWorker(db *sql.DB, service *Service, contextBuilder *ContextBuilder, conversations *ConversationStore, memories *MemoryStore, notificationService notifications.Service, prompts *PromptStore) *OwnerInitiationWorker {
	return &OwnerInitiationWorker{
		DB: db, Service: service, Context: contextBuilder, Conversations: conversations,
		Memories: memories, Notifications: notificationService, Prompts: prompts,
		Interval: defaultOwnerInitiationInterval, Cooldown: defaultOwnerInitiationCooldown,
	}
}

// Run is intentionally inert. Autonomous initiation is event-driven and must
// be invoked explicitly after a significant, deduplicated event; server startup
// and elapsed wall-clock time are not valid reasons to contact an LLM.
func (w *OwnerInitiationWorker) Run(ctx context.Context) error {
	if w == nil {
		return errors.New("owner initiation worker is nil")
	}
	<-ctx.Done()
	return ctx.Err()
}

func (w *OwnerInitiationWorker) RunOnce(ctx context.Context) (bool, error) {
	return w.RunRoleOnce(ctx, RoleOwner)
}

// RunRoleOnce evaluates a single role's initiative. Callers must invoke it only
// after an event/rule has identified a concrete reason to consider outreach.
func (w *OwnerInitiationWorker) RunRoleOnce(ctx context.Context, role Role) (bool, error) {
	return w.RunRoleOnceWithContext(ctx, role, "")
}

// RunRoleOnceWithContext evaluates a role using a concrete event supplied by a trigger rule.
func (w *OwnerInitiationWorker) RunRoleOnceWithContext(ctx context.Context, role Role, triggerContext string) (bool, error) {
	if w == nil || w.DB == nil || w.Service == nil || !w.Service.Enabled() || w.Conversations == nil {
		return false, errors.New("AI role initiation dependencies are not configured")
	}
	roleContext := NewRoleEngine().Resolve(string(role), string(RoleCurator))
	role = roleContext.ID
	prompts := w.Prompts
	if prompts == nil {
		prompts = NewPromptStore("")
	}
	rolePrompt, err := prompts.Role(role)
	if err != nil {
		return false, err
	}
	decisionPrompt := "Ты действуешь в роли " + roleContext.Title + " системы SisFlow.\n" + rolePrompt + `
Самостоятельно оцени, есть ли сейчас конкретное основание начать разговор с пользователем.
Учитывай только основания, относящиеся к твоей роли. Не инициируй разговор из-за самого факта запуска сервера или прошедшего времени.
Верни только JSON: {"decision":"no_action"} либо {"decision":"initiate","reason":"...","topic":"..."}.
Не выдумывай факты и не трактуй отсутствие данных как проблему.`
	openingPrompt := "Ты действуешь в роли " + roleContext.Title + " системы SisFlow.\n" + rolePrompt + `
Сформулируй естественное первое сообщение пользователю по указанным основанию и теме. Не упоминай внутренние процессы, модели или телеметрию.`

	contextText := ""
	if w.Context != nil {
		contextText, err = w.Context.Build(ctx, ownerInitiationUserID)
		if err != nil {
			return false, fmt.Errorf("build AI role context: %w", err)
		}
	}
	if strings.TrimSpace(triggerContext) != "" {
		contextText += "\n\nКОНКРЕТНОЕ СОБЫТИЕ, КОТОРОЕ ВЫЗВАЛО ПРОВЕРКУ ИНИЦИАТИВЫ:\n" + triggerContext
	}
	memoryText := ""
	memoryQuery := ""
	var retrievedMemories []Memory
	retrievalMode := ""
	var historyMatches []ConversationMessageMatch
	query := strings.TrimSpace(contextText)
	if len([]rune(query)) > 3500 {
		query = string([]rune(query)[:3500])
	}
	if query != "" {
		vector, _, embedErr := w.Service.Embed(ctx, query)
		memoryQuery = query
		if w.Memories != nil {
			// Memory retrieval must remain available when the embedding provider is
			// temporarily unavailable. Search falls back to Russian full text when
			// the query vector is absent or invalid.
			memoryVector := vector
			if embedErr != nil || len(memoryVector) != 1536 {
				memoryVector = nil
			}
			found, mode, searchErr := w.Memories.Search(ctx, ownerInitiationUserID, query, memoryVector, 8)
			if searchErr != nil {
				log.Printf("[AI][warn] event=ai.owner_initiation.memory_search_failed mode=%q error=%q", mode, searchErr)
			} else if len(found) > 0 {
				retrievedMemories, retrievalMode = found, mode
				var b strings.Builder
				b.WriteString("РЕЛЕВАНТНАЯ ДОЛГОВРЕМЕННАЯ ПАМЯТЬ (" + mode + "):\n")
				for _, item := range found {
					fmt.Fprintf(&b, "- [%s] %s\n", item.Type, item.Content)
				}
				memoryText += b.String()
				log.Printf("[AI][info] event=ai.owner_initiation.memory_retrieved mode=%s count=%d", mode, len(found))
			}
		}
		if embedErr == nil && len(vector) == 1536 && w.Conversations != nil {
			matches, searchErr := w.Conversations.SearchSimilarMessages(ctx, ownerInitiationUserID, vector, 0, 8)
			if searchErr == nil && len(matches) > 0 {
				historyMatches = matches
				var b strings.Builder
				b.WriteString("РЕЛЕВАНТНЫЕ ФРАГМЕНТЫ ИСТОРИИ ДИАЛОГОВ (pgvector):\n")
				for _, item := range matches {
					fmt.Fprintf(&b, "- [%s] %s\n", item.Role, item.Content)
				}
				memoryText += b.String()
			}
		} else if embedErr != nil {
			log.Printf("[AI][debug] event=ai.owner_initiation.embedding_unavailable error=%q", embedErr)
		}
	}

	decisionMessages := []Message{
		{Role: "system", Content: decisionPrompt},
		{Role: "user", Content: "Текущий контекст SisFlow:\n" + contextText + "\n\n" + memoryText},
	}
	decisionRaw, decisionModel, err := w.Service.ChatWithModelForRole(ctx, role, decisionMessages)
	if err != nil {
		return false, fmt.Errorf("ask AI role for initiation decision: %w", err)
	}
	decision, err := parseOwnerInitiationDecision(decisionRaw)
	if err != nil {
		return false, fmt.Errorf("parse Owner initiation decision from %s: %w", decisionModel, err)
	}
	if decision.Decision == "no_action" {
		log.Printf("[AI][info] event=ai.role_initiation.no_action reason=%q", decision.Reason)
		return false, nil
	}

	openingMessages := []Message{
		{Role: "system", Content: openingPrompt},
		{Role: "user", Content: "Причина инициативы: " + decision.Reason + "\nТема: " + decision.Topic + "\n\nКонтекст SisFlow:\n" + contextText + "\n\n" + memoryText},
	}
	opening, model, err := w.Service.ChatWithModelForRole(ctx, role, openingMessages)
	if err != nil {
		return false, fmt.Errorf("generate AI role opening message: %w", err)
	}
	opening = strings.TrimSpace(opening)
	if opening == "" {
		return false, errors.New("Owner generated an empty opening message")
	}

	// Claim the cooldown atomically after the model has made a positive
	// decision and generated the opening message.
	cooldown := w.Cooldown
	if cooldown <= 0 {
		cooldown = defaultOwnerInitiationCooldown
	}
	result, err := w.DB.ExecContext(ctx, `
		INSERT INTO public.ai_role_initiation_state(user_id,role,last_initiated_at,last_reason)
		VALUES($1,$2,now(),$3)
		ON CONFLICT(user_id,role) DO UPDATE
		SET last_initiated_at=now(),last_reason=EXCLUDED.last_reason,updated_at=now()
		WHERE public.ai_role_initiation_state.last_initiated_at IS NULL OR public.ai_role_initiation_state.last_initiated_at <= now()-($4 * interval '1 second')`,
		ownerInitiationUserID, string(role), decision.Reason, cooldown.Seconds())
	if err != nil {
		return false, fmt.Errorf("claim AI role initiation cooldown: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	if affected == 0 {
		log.Printf("[AI][info] event=ai.role_initiation.suppressed reason=cooldown")
		return false, nil
	}

	conversation, err := w.Conversations.Create(ctx, ownerInitiationUserID, string(role))
	if err != nil {
		w.releaseCooldown(ctx, role)
		return false, fmt.Errorf("create AI role conversation: %w", err)
	}
	savedOpening, err := w.Conversations.Append(ctx, conversation.ID, "assistant", opening, map[string]any{
		"source": "ai_role_autonomous_initiation", "role": string(role),
		"reason": decision.Reason, "topic": decision.Topic, "model": model,
	})
	if err != nil {
		w.releaseCooldown(ctx, role)
		return false, fmt.Errorf("save AI role opening message: %w", err)
	}
	if vector, embeddingModel, embedErr := w.Service.Embed(ctx, opening); embedErr == nil {
		if indexErr := w.Conversations.IndexEmbedding(ctx, savedOpening.ID, vector, embeddingModel); indexErr != nil {
			log.Printf("[AI][warn] event=ai.role_initiation.opening_embedding_failed message_id=%d error=%q", savedOpening.ID, indexErr)
		}
	}
	if w.Memories != nil && len(retrievedMemories) > 0 {
		if auditErr := w.Memories.RecordRetrieval(ctx, ownerInitiationUserID, conversation.ID, memoryQuery, retrievalMode, retrievedMemories); auditErr != nil {
			log.Printf("[AI][warn] event=ai.role_initiation.memory_audit_failed error=%q", auditErr)
		}
	}
	if w.Notifications != nil {
		if err := w.Notifications.Send(ctx, notifications.Message{
			UserKey: ownerInitiationUserID, Type: "info",
			SourceEventID: "ai-role-initiation:" + conversation.ID,
			Title:         roleContext.Title + " начал диалог", Body: opening,
			Channels: []notifications.Channel{notifications.ChannelInApp},
			Metadata: map[string]interface{}{
				"source": "ai_role_initiation", "conversation_id": conversation.ID,
				"role": string(role), "topic": decision.Topic,
			},
		}); err != nil {
			log.Printf("[AI][warn] event=ai.role_initiation.notification_failed conversation_id=%q error=%q", conversation.ID, err)
		}
	}
	log.Printf("[AI][info] event=ai.role_initiation.started role=%q conversation_id=%q topic=%q model=%q semantic_history_matches=%d", role, conversation.ID, decision.Topic, model, len(historyMatches))
	return true, nil
}

func (w *OwnerInitiationWorker) releaseCooldown(ctx context.Context, role Role) {
	_, err := w.DB.ExecContext(ctx, `UPDATE public.ai_role_initiation_state SET last_initiated_at=NULL WHERE user_id=$1 AND role=$2`, ownerInitiationUserID, string(role))
	if err != nil {
		log.Printf("[AI][warn] event=ai.role_initiation.cooldown_release_failed error=%q", err)
	}
}

func parseOwnerInitiationDecision(raw string) (OwnerInitiationDecision, error) {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "```json")
	raw = strings.TrimPrefix(raw, "```")
	raw = strings.TrimSuffix(raw, "```")
	raw = strings.TrimSpace(raw)
	start, end := strings.Index(raw, "{"), strings.LastIndex(raw, "}")
	if start < 0 || end < start {
		return OwnerInitiationDecision{}, errors.New("response does not contain a JSON object")
	}
	var decision OwnerInitiationDecision
	if err := json.Unmarshal([]byte(raw[start:end+1]), &decision); err != nil {
		return OwnerInitiationDecision{}, err
	}
	decision.Decision = strings.ToLower(strings.TrimSpace(decision.Decision))
	decision.Reason = strings.TrimSpace(decision.Reason)
	decision.Topic = strings.TrimSpace(decision.Topic)
	switch decision.Decision {
	case "no_action":
		return decision, nil
	case "initiate":
		if decision.Reason == "" || decision.Topic == "" {
			return OwnerInitiationDecision{}, errors.New("initiate decision requires reason and topic")
		}
		return decision, nil
	default:
		return OwnerInitiationDecision{}, fmt.Errorf("unsupported decision %q", decision.Decision)
	}
}
