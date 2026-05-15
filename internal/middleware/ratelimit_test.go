package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rodrigocavalhero/rate-limiter/internal/limiter"
	"github.com/rodrigocavalhero/rate-limiter/internal/middleware"
	"github.com/rodrigocavalhero/rate-limiter/internal/storage/memory"
)

func TestMiddlewareReturns429WithExactBody(t *testing.T) {
	svc := limiter.NewService(memory.NewStore(), limiter.Config{
		IPLimitPerSecond:  1,
		BlockDurationSecs: 300,
		RateWindowSeconds: 1,
	})

	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	handler := middleware.RateLimit(svc)(next)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "203.0.113.1:12345"

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("first request status = %d, want 200", rec.Code)
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("second request status = %d, want 429", rec.Code)
	}

	wantBody := limiter.BlockedMessage
	if rec.Body.String() != wantBody {
		t.Fatalf("body = %q, want %q", rec.Body.String(), wantBody)
	}
}

func TestMiddlewareUsesAPIKeyHeader(t *testing.T) {
	svc := limiter.NewService(memory.NewStore(), limiter.Config{
		IPLimitPerSecond:  1,
		BlockDurationSecs: 300,
		RateWindowSeconds: 1,
		TokenLimits:       map[string]int{"vip": 3},
	})

	handler := middleware.RateLimit(svc)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	for i := 0; i < 3; i++ {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = "203.0.113.2:12345"
		req.Header.Set("API_KEY", "vip")

		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("token request %d status = %d, want 200", i+1, rec.Code)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "203.0.113.2:12345"
	req.Header.Set("API_KEY", "vip")

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("fourth token request status = %d, want 429", rec.Code)
	}
}
