package limiter_test

import (
	"context"
	"testing"

	"github.com/rodrigocavalhero/rate-limiter/internal/limiter"
	"github.com/rodrigocavalhero/rate-limiter/internal/storage/memory"
)

func newTestService(t *testing.T, ipLimit int, tokenLimits map[string]int) *limiter.Service {
	t.Helper()
	return limiter.NewService(memory.NewStore(), limiter.Config{
		IPLimitPerSecond:  ipLimit,
		BlockDurationSecs: 300,
		RateWindowSeconds: 1,
		TokenLimits:       tokenLimits,
	})
}

func TestIPRateLimitBlocksAfterExceedingLimit(t *testing.T) {
	svc := newTestService(t, 3, nil)
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		result, err := svc.Check(ctx, "10.0.0.1", "")
		if err != nil {
			t.Fatalf("request %d: %v", i+1, err)
		}
		if !result.Allowed {
			t.Fatalf("request %d should be allowed", i+1)
		}
	}

	result, err := svc.Check(ctx, "10.0.0.1", "")
	if err != nil {
		t.Fatalf("exceeding request: %v", err)
	}
	if result.Allowed {
		t.Fatal("expected request to be denied after exceeding IP limit")
	}
}

func TestBlockedIPRejectsImmediately(t *testing.T) {
	svc := newTestService(t, 2, nil)
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		_, _ = svc.Check(ctx, "10.0.0.2", "")
	}

	result, err := svc.Check(ctx, "10.0.0.2", "")
	if err != nil {
		t.Fatalf("blocked request: %v", err)
	}
	if result.Allowed {
		t.Fatal("expected blocked IP to be rejected")
	}
	if !result.Blocked {
		t.Fatal("expected blocked flag to be true")
	}
}

func TestTokenLimitTakesPrecedenceOverIP(t *testing.T) {
	svc := newTestService(t, 2, map[string]int{"premium-token": 5})
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		result, err := svc.Check(ctx, "10.0.0.3", "premium-token")
		if err != nil {
			t.Fatalf("token request %d: %v", i+1, err)
		}
		if !result.Allowed {
			t.Fatalf("token request %d should be allowed (limit 5)", i+1)
		}
		if result.KeyType != "token" {
			t.Fatalf("expected token key type, got %q", result.KeyType)
		}
	}

	result, err := svc.Check(ctx, "10.0.0.3", "premium-token")
	if err != nil {
		t.Fatalf("exceeding token request: %v", err)
	}
	if result.Allowed {
		t.Fatal("expected token request to be denied after exceeding token limit")
	}
}

func TestTokenAllowsMoreRequestsThanIPLimit(t *testing.T) {
	svc := newTestService(t, 2, map[string]int{"premium-token": 5})
	ctx := context.Background()

	for i := 0; i < 4; i++ {
		result, err := svc.Check(ctx, "10.0.0.5", "premium-token")
		if err != nil {
			t.Fatalf("request %d: %v", i+1, err)
		}
		if !result.Allowed {
			t.Fatalf("token request %d should pass IP limit of 2 because token limit is 5", i+1)
		}
	}
}

func TestUnknownTokenFallsBackToIPLimit(t *testing.T) {
	svc := newTestService(t, 2, map[string]int{"known": 100})
	ctx := context.Background()

	for i := 0; i < 2; i++ {
		result, err := svc.Check(ctx, "10.0.0.4", "unknown-token")
		if err != nil {
			t.Fatalf("request %d: %v", i+1, err)
		}
		if !result.Allowed || result.KeyType != "ip" {
			t.Fatalf("request %d should use IP limit", i+1)
		}
	}

	result, err := svc.Check(ctx, "10.0.0.4", "unknown-token")
	if err != nil {
		t.Fatalf("exceeding request: %v", err)
	}
	if result.Allowed {
		t.Fatal("expected IP fallback limit to block request")
	}
}

func TestDifferentIPsAreIsolated(t *testing.T) {
	svc := newTestService(t, 1, nil)
	ctx := context.Background()

	first, err := svc.Check(ctx, "10.0.0.10", "")
	if err != nil || !first.Allowed {
		t.Fatalf("first IP request: allowed=%v err=%v", first.Allowed, err)
	}

	second, err := svc.Check(ctx, "10.0.0.11", "")
	if err != nil || !second.Allowed {
		t.Fatalf("second IP should have its own quota: allowed=%v err=%v", second.Allowed, err)
	}
}
