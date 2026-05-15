package memory

import (
	"context"
	"sync"
	"time"
)

type counterEntry struct {
	count     int
	expiresAt time.Time
}

type blockEntry struct {
	expiresAt time.Time
}

// Store is an in-memory implementation of storage.Strategy useful for tests and local development.
type Store struct {
	mu       sync.Mutex
	counters map[string]counterEntry
	blocks   map[string]blockEntry
}

// NewStore creates an in-memory storage strategy.
func NewStore() *Store {
	return &Store{
		counters: make(map[string]counterEntry),
		blocks:   make(map[string]blockEntry),
	}
}

func (s *Store) IsBlocked(_ context.Context, key string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.pruneExpired()
	entry, ok := s.blocks["block:"+key]
	return ok && time.Now().Before(entry.expiresAt), nil
}

func (s *Store) SetBlock(_ context.Context, key string, durationSeconds int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.blocks["block:"+key] = blockEntry{
		expiresAt: time.Now().Add(time.Duration(durationSeconds) * time.Second),
	}
	return nil
}

func (s *Store) AllowRequest(_ context.Context, key string, limit int, windowSeconds int) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.pruneExpired()

	rateKey := "rate:" + key
	now := time.Now()
	window := time.Duration(windowSeconds) * time.Second

	entry, ok := s.counters[rateKey]
	if !ok || now.After(entry.expiresAt) {
		s.counters[rateKey] = counterEntry{count: 1, expiresAt: now.Add(window)}
		return true, nil
	}

	entry.count++
	s.counters[rateKey] = entry
	return entry.count <= limit, nil
}

func (s *Store) Close() error {
	return nil
}

func (s *Store) pruneExpired() {
	now := time.Now()
	for key, entry := range s.blocks {
		if !now.Before(entry.expiresAt) {
			delete(s.blocks, key)
		}
	}
	for key, entry := range s.counters {
		if now.After(entry.expiresAt) {
			delete(s.counters, key)
		}
	}
}
