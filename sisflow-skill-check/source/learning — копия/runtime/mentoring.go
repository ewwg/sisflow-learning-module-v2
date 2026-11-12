package runtime

// MentoringResponse is a coaching reaction grounded in the latest evaluated action.
type MentoringResponse struct {
	Kind    string `json:"kind"`
	Focus   string `json:"focus"`
	Message string `json:"message"`
}

func BuildMentoring(last *Evaluation, metrics *Metrics) *MentoringResponse {
	if last == nil || metrics == nil {
		return nil
	}
	switch {
	case !last.Correct && metrics.ConsecutiveWrong() >= 3:
		return &MentoringResponse{Kind: "reframe", Focus: last.Operation, Message: "Остановись на одном решающем признаке. Сначала назови, что именно нужно различить, затем проверь варианты по этому признаку."}
	case !last.Correct:
		return &MentoringResponse{Kind: "targeted_hint", Focus: last.Operation, Message: "Не меняй ответ наугад. Найди решающий признак в условии и сопоставь его с выбранным вариантом."}
	case metrics.ConsecutiveCorrect() >= 5:
		return &MentoringResponse{Kind: "increase_challenge", Focus: last.Operation, Message: "Пять верных ответов подряд — сигнал устойчивости. Проверь этот навык на новом примере без знакомой формулировки."}
	default:
		return &MentoringResponse{Kind: "consolidate", Focus: last.Operation, Message: "Верно. Зафиксируй, какой признак определил ответ, чтобы применить тот же способ на другом примере."}
	}
}
