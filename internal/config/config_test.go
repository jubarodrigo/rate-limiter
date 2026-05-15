package config_test

import (
	"os"
	"testing"

	"github.com/rodrigocavalhero/rate-limiter/internal/config"
)

func TestLoadParsesTokenLimits(t *testing.T) {
	t.Setenv("IP_LIMIT_PER_SECOND", "5")
	t.Setenv("BLOCK_DURATION_SECONDS", "60")
	t.Setenv("TOKEN_LIMITS", "alpha:10,beta:20")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if cfg.IPLimitPerSecond != 5 {
		t.Fatalf("IP limit = %d, want 5", cfg.IPLimitPerSecond)
	}
	if cfg.TokenLimits["alpha"] != 10 {
		t.Fatalf("alpha limit = %d, want 10", cfg.TokenLimits["alpha"])
	}
	if cfg.TokenLimits["beta"] != 20 {
		t.Fatalf("beta limit = %d, want 20", cfg.TokenLimits["beta"])
	}
}

func TestLoadRejectsInvalidTokenLimits(t *testing.T) {
	t.Setenv("TOKEN_LIMITS", "invalid-entry")

	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error for invalid TOKEN_LIMITS")
	}
}

func TestLoadUsesDefaultsWhenUnset(t *testing.T) {
	for _, key := range []string{
		"IP_LIMIT_PER_SECOND",
		"BLOCK_DURATION_SECONDS",
		"TOKEN_LIMITS",
	} {
		_ = os.Unsetenv(key)
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if cfg.IPLimitPerSecond != 10 {
		t.Fatalf("default IP limit = %d, want 10", cfg.IPLimitPerSecond)
	}
}
