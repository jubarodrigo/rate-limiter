package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	blockKeyPrefix = "block:"
	rateKeyPrefix  = "rate:"
)

// allowScript atomically increments a per-window counter and returns 1 if allowed, 0 if over limit.
var allowScript = redis.NewScript(`
local key = KEYS[1]
local limit = tonumber(ARGV[1])
local window = tonumber(ARGV[2])

local current = redis.call('INCR', key)
if current == 1 then
    redis.call('EXPIRE', key, window)
end

if current > limit then
    return 0
end
return 1
`)

// Store implements storage.Strategy using Redis.
type Store struct {
	client *redis.Client
}

// NewStore creates a Redis-backed storage strategy.
func NewStore(addr, password string, db int) (*Store, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis ping: %w", err)
	}

	return &Store{client: client}, nil
}

// NewStoreWithClient is used in tests to inject a custom Redis client.
func NewStoreWithClient(client *redis.Client) *Store {
	return &Store{client: client}
}

func (s *Store) IsBlocked(ctx context.Context, key string) (bool, error) {
	exists, err := s.client.Exists(ctx, blockKeyPrefix+key).Result()
	if err != nil {
		return false, err
	}
	return exists > 0, nil
}

func (s *Store) SetBlock(ctx context.Context, key string, durationSeconds int) error {
	return s.client.Set(ctx, blockKeyPrefix+key, "1", time.Duration(durationSeconds)*time.Second).Err()
}

func (s *Store) AllowRequest(ctx context.Context, key string, limit int, windowSeconds int) (bool, error) {
	result, err := allowScript.Run(ctx, s.client, []string{rateKeyPrefix + key}, limit, windowSeconds).Int()
	if err != nil {
		return false, err
	}
	return result == 1, nil
}

func (s *Store) Close() error {
	return s.client.Close()
}
