package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/sisflow/learning-module/internal/ai"
)

const (
	maxAIRequestBytes = 64 << 10
	maxAIHistoryItems = 24
	maxAIMessageChars = 8000
	maxAIContextChars = 32000
)

type AIChatHandler struct {
	Service        *ai.Service
	ContextBuilder *ai.ContextBuilder
}

type aiChatRequest struct {
	Messages []ai.Message `json:"messages"`
}

func (h *AIChatHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/api/v1/ai/status" {
		h.status(w, r)
		return
	}
	if r.URL.Path == "/api/v1/ai/chat" {
		h.chat(w, r)
		return
	}
	http.NotFound(w, r)
}

func (h *AIChatHandler) status(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeAIError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if h == nil || h.Service == nil {
		writeAIJSON(w, http.StatusOK, map[string]any{"enabled": false, "provider": "openai-compatible", "model": ""})
		return
	}
	writeAIJSON(w, http.StatusOK, h.Service.PublicStatus())
}

func (h *AIChatHandler) chat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeAIError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if h == nil || h.Service == nil || !h.Service.Enabled() {
		writeAIError(w, http.StatusServiceUnavailable, "Внешний ИИ отключён или не настроен. Проверьте секцию ai/llm в config.json и API-ключ в окружении.")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxAIRequestBytes)
	defer r.Body.Close()
	var input aiChatRequest
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&input); err != nil {
		writeAIError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeAIError(w, http.StatusBadRequest, "request must contain a single JSON object")
		return
	}
	if err := validateAIConversation(input.Messages); err != nil {
		writeAIError(w, http.StatusBadRequest, err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 50*time.Second)
	defer cancel()
	messages := input.Messages
	if h.ContextBuilder != nil {
		contextText, contextErr := h.ContextBuilder.Build(ctx, "local-user")
		if contextErr != nil {
			// Context is an enrichment layer: a context-source failure must not
			// take down the already-working AI Gateway.
			log.Printf("[AI][warn] event=ai.context.build_failed error=%q", contextErr.Error())
		} else if strings.TrimSpace(contextText) != "" {
			messages = append([]ai.Message{{Role: "system", Content: contextText}}, messages...)
		}
	}
	answer, usedModel, err := h.Service.ChatWithModel(ctx, messages)
	if err != nil {
		if errors.Is(err, ai.ErrNotConfigured) {
			writeAIError(w, http.StatusServiceUnavailable, "Внешний ИИ не настроен.")
			return
		}
		writeAIError(w, http.StatusBadGateway, "Не удалось получить ответ от внешнего ИИ. Проверьте настройки провайдера и повторите попытку.")
		return
	}
	writeAIJSON(w, http.StatusOK, map[string]string{
		"message":  answer,
		"provider": h.Service.PublicStatus()["provider"].(string),
		"model":    usedModel,
	})
}

func validateAIConversation(messages []ai.Message) error {
	if len(messages) == 0 || len(messages) > maxAIHistoryItems {
		return errors.New("messages must contain between 1 and 24 items")
	}
	total := 0
	for i, message := range messages {
		if message.Role != "user" && message.Role != "assistant" {
			return errors.New("message role must be user or assistant")
		}
		content := strings.TrimSpace(message.Content)
		if content == "" || len([]rune(content)) > maxAIMessageChars {
			return errors.New("each message must contain 1 to 8000 characters")
		}
		total += len([]rune(content))
		if total > maxAIContextChars {
			return errors.New("conversation context is too long")
		}
		if i == len(messages)-1 && message.Role != "user" {
			return errors.New("the last message must be from the user")
		}
	}
	return nil
}

func writeAIJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeAIError(w http.ResponseWriter, status int, message string) {
	writeAIJSON(w, status, map[string]string{"error": message})
}
