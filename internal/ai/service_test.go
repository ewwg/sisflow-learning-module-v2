package ai

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestOpenAICompatibleProviderSendsSystemInstructionAndConversation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-secret" {
			t.Fatalf("authorization = %q", got)
		}
		var request chatCompletionsRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatal(err)
		}
		if request.Model != "test-model" || len(request.Messages) != 2 {
			t.Fatalf("unexpected request payload: %#v", request)
		}
		if request.Messages[0].Role != "system" || request.Messages[0].Content != "test instruction" {
			t.Fatalf("system instruction not prepended: %#v", request.Messages)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"Hello from test"}}]}`))
	}))
	defer server.Close()

	service := NewService(Config{
		Provider: "openai-compatible", BaseURL: server.URL + "/v1", APIKey: "test-secret", Enabled: true,
		Models: []string{"test-model"}, Timeout: time.Second, SystemInstruction: "test instruction",
	}, nil)
	answer, err := service.Chat(context.Background(), []Message{{Role: "user", Content: "Hello"}})
	if err != nil {
		t.Fatal(err)
	}
	if answer != "Hello from test" {
		t.Fatalf("answer = %q", answer)
	}
}

func TestServiceRequiresCredentials(t *testing.T) {
	service := NewService(Config{Enabled: true, Models: []string{"test-model"}}, nil)
	if service.Enabled() {
		t.Fatal("service must be disabled without an API key")
	}
	if _, err := service.Chat(context.Background(), []Message{{Role: "user", Content: "hello"}}); err != ErrNotConfigured {
		t.Fatalf("error = %v, want ErrNotConfigured", err)
	}
}

func TestOpenAICompatibleProviderReturnsProviderHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":{"message":"invalid key"}}`))
	}))
	defer server.Close()
	provider := NewOpenAICompatibleProvider(server.Client())
	_, err := provider.Chat(context.Background(), Config{
		BaseURL: server.URL, APIKey: "bad", Model: "test", Timeout: time.Second,
	}, []Message{{Role: "user", Content: "hello"}})
	if err == nil || !strings.Contains(err.Error(), "HTTP 401") {
		t.Fatalf("error = %v, want HTTP 401", err)
	}
}

type recordingProvider struct{ seen []string }

func (p *recordingProvider) Chat(_ context.Context, cfg Config, _ []Message) (string, error) {
	p.seen = append(p.seen, cfg.Model)
	if cfg.Model == "first" {
		return "", errors.New("model unavailable")
	}
	return "answer from " + cfg.Model, nil
}

func TestServiceFallsBackThroughConfiguredModels(t *testing.T) {
	provider := &recordingProvider{}
	service := NewService(Config{Enabled: true, Provider: "openrouter", APIKey: "secret", Models: []string{"first", "second"}}, provider)
	answer, usedModel, err := service.ChatWithModel(context.Background(), []Message{{Role: "user", Content: "hello"}})
	if err != nil {
		t.Fatal(err)
	}
	if answer != "answer from second" || usedModel != "second" {
		t.Fatalf("answer=%q model=%q", answer, usedModel)
	}
	if strings.Join(provider.seen, ",") != "first,second" {
		t.Fatalf("models tried: %v", provider.seen)
	}
}

func TestOpenAICompatibleProviderSendsTemperature(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request chatCompletionsRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatal(err)
		}
		if request.Temperature == nil || *request.Temperature != 0.7 {
			t.Fatalf("temperature = %#v", request.Temperature)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"ok"}}]}`))
	}))
	defer server.Close()
	provider := NewOpenAICompatibleProvider(server.Client())
	_, err := provider.Chat(context.Background(), Config{BaseURL: server.URL, APIKey: "secret", Model: "m", Temperature: 0.7}, []Message{{Role: "user", Content: "hi"}})
	if err != nil {
		t.Fatal(err)
	}
}
