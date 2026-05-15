package storage

import "context"

// Strategy defines the persistence contract for rate limiting state.
// Implementations (e.g. Redis) can be swapped without changing business logic.
type Strategy interface {
	IsBlocked(ctx context.Context, key string) (bool, error)
	SetBlock(ctx context.Context, key string, durationSeconds int) error
	AllowRequest(ctx context.Context, key string, limit int, windowSeconds int) (allowed bool, err error)
	Close() error
}
