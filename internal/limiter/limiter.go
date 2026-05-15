package limiter

import (
	"context"
	"fmt"

	"github.com/rodrigocavalhero/rate-limiter/internal/storage"
)

const BlockedMessage = "you have reached the maximum number of requests or actions allowed within a certain time frame"

// Config drives rate limiting rules for IPs and tokens.
type Config struct {
	IPLimitPerSecond  int
	BlockDurationSecs int
	RateWindowSeconds int
	TokenLimits       map[string]int
}

// Service contains the business logic for rate limiting, decoupled from HTTP.
type Service struct {
	store  storage.Strategy
	config Config
}

// NewService creates a rate limiter service.
func NewService(store storage.Strategy, cfg Config) *Service {
	return &Service{store: store, config: cfg}
}

// Result describes whether a request is allowed.
type Result struct {
	Allowed bool
	Blocked bool
	KeyType string
}

// Check evaluates a request for the given client IP and optional API token.
// Token limits take precedence over IP limits when a configured token is provided.
func (s *Service) Check(ctx context.Context, clientIP, token string) (Result, error) {
	key, limit, keyType := s.resolveKey(clientIP, token)

	blocked, err := s.store.IsBlocked(ctx, key)
	if err != nil {
		return Result{}, fmt.Errorf("check block: %w", err)
	}
	if blocked {
		return Result{Allowed: false, Blocked: true, KeyType: keyType}, nil
	}

	allowed, err := s.store.AllowRequest(ctx, key, limit, s.config.RateWindowSeconds)
	if err != nil {
		return Result{}, fmt.Errorf("allow request: %w", err)
	}
	if allowed {
		return Result{Allowed: true, KeyType: keyType}, nil
	}

	if err := s.store.SetBlock(ctx, key, s.config.BlockDurationSecs); err != nil {
		return Result{}, fmt.Errorf("set block: %w", err)
	}

	return Result{Allowed: false, Blocked: false, KeyType: keyType}, nil
}

func (s *Service) resolveKey(clientIP, token string) (key string, limit int, keyType string) {
	if token != "" {
		if tokenLimit, ok := s.config.TokenLimits[token]; ok {
			return "token:" + token, tokenLimit, "token"
		}
	}
	return "ip:" + clientIP, s.config.IPLimitPerSecond, "ip"
}
