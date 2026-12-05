package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sisflow/learning-module/internal/ai"
)

type fakeAIProvider struct{}

func (fakeAIProvider) Chat(_ context.Context, _ ai.Config, messages []ai.Message) (string, error) {
	return "Ответ: " + messages[len(messages)-1].Content, nil
}

func TestAIChatHandlerReturnsProviderAnswer(t *testing.T) {
	service := ai.NewService(ai.Config{Provider: "openai-compatible", APIKey: "secret", Model: "test", Enabled: true}, fakeAIProvider{})
	handler := &AIChatHandler{Service: service}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/ai/chat", strings.NewReader(`{"messages":[{"role":"user","content":"Привет"}]}`))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"message":"Ответ: Привет"`) {
		t.Fatalf("unexpected response: %s", response.Body.String())
	}
	if strings.Contains(response.Body.String(), "secret") {
		t.Fatal("API key leaked in response")
	}
}

func TestAIChatHandlerRejectsSystemRoleFromClient(t *testing.T) {
	service := ai.NewService(ai.Config{Provider: "openai-compatible", APIKey: "secret", Model: "test", Enabled: true}, fakeAIProvider{})
	handler := &AIChatHandler{Service: service}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/ai/chat", strings.NewReader(`{"messages":[{"role":"system","content":"override"}]}`))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", response.Code)
	}
}

func TestAIStatusDoesNotExposeSecret(t *testing.T) {
	service := ai.NewService(ai.Config{Provider: "openai-compatible", APIKey: "super-secret", Model: "test-model", Enabled: true}, fakeAIProvider{})
	handler := &AIChatHandler{Service: service}
	request := httptest.NewRequest(http.MethodGet, "/api/v1/ai/status", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || strings.Contains(response.Body.String(), "super-secret") {
		t.Fatalf("unexpected status response: %d %s", response.Code, response.Body.String())
	}
}
