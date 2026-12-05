package ai

import (
	"strings"
	"time"
)

// Config is the LLM connection and generation configuration. The API key and
// Enabled flag are injected by the server configuration loader and are never
// serialized to clients.
type Config struct {
	Provider          string        `json:"provider"`
	BaseURL           string        `json:"base_url"`
	Models            []string      `json:"models"`
	Model             string        `json:"-"` // selected model; kept for provider adapter compatibility
	APIKey            string        `json:"-"`
	Temperature       float64       `json:"temperature"`
	MaxOutputTokens   int           `json:"max_tokens"`
	Timeout           time.Duration `json:"-"`
	TimeoutSeconds    int           `json:"timeout_seconds,omitempty"`
	Proxy             string        `json:"proxy,omitempty"`
	SystemInstruction string        `json:"-"`
	EmbeddingModel    string        `json:"embedding_model,omitempty"`
	Enabled           bool          `json:"-"`
}

func (c Config) ModelList() []string {
	models := make([]string, 0, len(c.Models)+1)
	seen := map[string]bool{}
	for _, model := range c.Models {
		model = strings.TrimSpace(model)
		if model != "" && !seen[model] {
			models = append(models, model)
			seen[model] = true
		}
	}
	if len(models) == 0 && strings.TrimSpace(c.Model) != "" {
		models = append(models, strings.TrimSpace(c.Model))
	}
	return models
}

func (c Config) EffectiveTimeout() time.Duration {
	if c.Timeout > 0 {
		return c.Timeout
	}
	if c.TimeoutSeconds > 0 {
		return time.Duration(c.TimeoutSeconds) * time.Second
	}
	// Zero means no AI-specific deadline. The caller's context remains the
	// sole authority for cancellation; defaults belong in DefaultConfig.
	return 0
}

func (c Config) IsEnabled() bool {
	provider := strings.ToLower(strings.TrimSpace(c.Provider))
	providerSupported := provider == "openrouter" || provider == "openai-compatible"
	return c.Enabled && providerSupported && strings.TrimSpace(c.APIKey) != "" && len(c.ModelList()) > 0
}
