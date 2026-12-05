package ai

import (
	"testing"
	"time"
)

func TestEffectiveTimeoutUsesExplicitConfiguration(t *testing.T) {
	for _, tc := range []struct {
		name string
		cfg  Config
		want time.Duration
	}{
		{name: "duration override", cfg: Config{Timeout: 2 * time.Minute, TimeoutSeconds: 30}, want: 2 * time.Minute},
		{name: "seconds from config", cfg: Config{TimeoutSeconds: 180}, want: 3 * time.Minute},
		{name: "no implicit fallback", cfg: Config{}, want: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.cfg.EffectiveTimeout(); got != tc.want {
				t.Fatalf("EffectiveTimeout() = %s, want %s", got, tc.want)
			}
		})
	}
}

func TestDefaultConfigHasExplicitRequestTimeout(t *testing.T) {
	if got := DefaultConfig().EffectiveTimeout(); got != 180*time.Second {
		t.Fatalf("DefaultConfig timeout = %s, want 3m", got)
	}
}
