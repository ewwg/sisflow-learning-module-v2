package notifications

import (
	"fmt"
	"strings"
)

// PolicyConfig controls channel selection and delivery semantics.
// Mode "fallback" stops after the first successful channel; "all" attempts
// every configured channel. An empty Channels list preserves Message.Channels.
type PolicyConfig struct {
	Mode     string    `json:"mode"`
	Channels []Channel `json:"channels,omitempty"`
}

func (p PolicyConfig) normalized() (PolicyConfig, error) {
	mode := strings.ToLower(strings.TrimSpace(p.Mode))
	if mode == "" {
		mode = "fallback"
	}
	if mode != "fallback" && mode != "all" {
		return PolicyConfig{}, fmt.Errorf("notification policy mode must be fallback or all, got %q", p.Mode)
	}
	p.Mode = mode
	for i, channel := range p.Channels {
		if strings.TrimSpace(string(channel)) == "" {
			return PolicyConfig{}, fmt.Errorf("notification policy channel at index %d is empty", i)
		}
	}
	return p, nil
}
