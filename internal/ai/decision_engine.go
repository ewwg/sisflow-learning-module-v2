package ai

import (
	"strings"
)

// Decision is a bounded interpretation of the current request. It describes
// how the shared AI core should respond; it does not authorize side effects.
type Decision struct {
	Intent           string   `json:"intent"`
	ResponseMode     string   `json:"response_mode"`
	ContextNeeded    bool     `json:"context_needed"`
	SuggestedSources []string `json:"suggested_sources,omitempty"`
	ActionClass      string   `json:"action_class"`
	Reason           string   `json:"reason"`
	SafetyBoundaries []string `json:"safety_boundaries,omitempty"`
}

type DecisionInput struct {
	Role    RoleContext
	Message string
}

type DecisionEngine struct{}

func NewDecisionEngine() *DecisionEngine { return &DecisionEngine{} }

// Decide uses transparent, conservative request cues. It does not infer
// personality, mental state, motivation, or skill level from telemetry.
func (e *DecisionEngine) Decide(input DecisionInput) Decision {
	msg := strings.ToLower(strings.TrimSpace(input.Message))
	decision := Decision{Intent: "dialogue", ResponseMode: "dialogue", ActionClass: "read_only_or_no_action", Reason: "Обычный диалог; дополнительные данные не требуются."}
	if containsAny(msg, "продолжи", "как мы решили", "мы обсуждали", "в прошлый раз", "ты помнишь", "что я говорил", "предыдущий разговор", "вернёмся к", "вернемся к", "continue", "as discussed", "last time") {
		decision.Intent = "continuity"
		decision.ResponseMode = "contextual_dialogue"
		decision.ContextNeeded = true
		decision.SuggestedSources = []string{"conversation_history", "learning_history"}
		decision.Reason = "Пользователь ссылается на предыдущий контекст или просит продолжить ранее начатую работу."
	} else if containsAny(msg, "прогресс", "статист", "метрик", "телеметр", "истори", "сесси", "результат", "мои ответы", "ошиб", "активност", "progress", "analytics", "telemetry", "history", "sessions") {
		decision.Intent = "analytics"
		decision.ResponseMode = "analysis"
		decision.ContextNeeded = true
		decision.SuggestedSources = []string{"telemetry", "sessions", "answers", "learning_history"}
		decision.Reason = "Запрос содержит признаки анализа активности, результатов или истории SisFlow."
	} else if containsAny(msg, "научи", "объясни", "урок", "упражнен", "трениров", "практик", "проверь мой ответ", "обуч", "lesson", "exercise", "teach") {
		decision.Intent = "learning"
		decision.ResponseMode = "mentoring"
		decision.ContextNeeded = true
		decision.SuggestedSources = []string{"knowledge_base", "answers", "learning_history"}
		decision.Reason = "Запрос относится к обучению или практике; учебный контекст может улучшить ответ."
	} else if containsAny(msg, "чувств", "пережива", "тревог", "тревож", "страшно", "стыд", "поддержи", "эмоци", "отношени", "feeling", "anxious") {
		decision.Intent = "reflection"
		decision.ResponseMode = "supportive_dialogue"
		decision.Reason = "Запрос содержит явный запрос на поддержку или рефлексию; это не является психологической оценкой пользователя."
	} else if containsAny(msg, "база знаний", "найди заметк", "найди материал", "документац", "спецификац", "knowledge base", "find note") {
		decision.Intent = "curation"
		decision.ResponseMode = "curation"
		decision.ContextNeeded = true
		decision.SuggestedSources = []string{"knowledge_base"}
		decision.Reason = "Запрос предполагает поиск материалов или знаний SisFlow."
	} else if input.Role.ID == RoleOwner && containsAny(msg, "настройк", "конфиг", "архитектур", "систем", "бд", "базе данных", "миграц", "sql", "api", "код", "сервер") {
		decision.Intent = "owner_control"
		decision.ResponseMode = "owner_assistance"
		decision.ContextNeeded = true
		decision.SuggestedSources = []string{"knowledge_base", "conversation_history", "telemetry"}
		decision.Reason = "Владелец запрашивает системную или административную помощь."
	}
	if input.Role.ID == RolePsychologist {
		decision.SafetyBoundaries = append(decision.SafetyBoundaries, "не ставить диагнозы", "не делать клинических выводов", "отделять слова пользователя от интерпретаций")
	}
	if input.Role.ID == RoleOwner {
		decision.SafetyBoundaries = append(decision.SafetyBoundaries, "роль Owner имеет статус Superuser", "выполнять только реально подключённые действия", "запись и изменение данных пока не подключены")
	}
	return decision
}

func (d Decision) SystemInstruction() string {
	sources := strings.Join(d.SuggestedSources, ", ")
	return "РЕШЕНИЕ DECISION ENGINE (вспомогательная маршрутизация, не факт о пользователе): intent=" + d.Intent +
		"; response_mode=" + d.ResponseMode + "; context_needed=" + boolText(d.ContextNeeded) + "; suggested_sources=" + sources +
		". Основание: " + d.Reason +
		". Это решение не даёт разрешения на запись, удаление, изменение настроек или запуск действий. " +
		"Не делай выводов о психологических свойствах, характере или устойчивых навыках пользователя на основании этой классификации."
}

func boolText(v bool) string {
	if v {
		return "true"
	}
	return "false"
}

func containsAny(s string, terms ...string) bool {
	for _, term := range terms {
		if strings.Contains(s, term) {
			return true
		}
	}
	return false
}
