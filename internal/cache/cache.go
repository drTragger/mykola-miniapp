// Package cache keeps the latest result of an expensive collection.
package cache

import (
	"context"
	"sync"
	"time"
)

type Snapshot[T any] struct {
	fetch   func() T
	onStore func(T)

	refreshing sync.Mutex // one collection at a time
	mu         sync.RWMutex
	value      T
	ready      bool
}

// New wraps fetch. onStore, when set, receives every new value.
func New[T any](fetch func() T, onStore func(T)) *Snapshot[T] {
	return &Snapshot[T]{fetch: fetch, onStore: onStore}
}

// Run refreshes the value until ctx is done.
func (s *Snapshot[T]) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		s.refresh(true)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Get returns the latest value and collects the first one when there is none yet.
func (s *Snapshot[T]) Get() T {
	if value, ok := s.peek(); ok {
		return value
	}
	s.refresh(false)
	value, _ := s.peek()
	return value
}

func (s *Snapshot[T]) peek() (T, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.value, s.ready
}

func (s *Snapshot[T]) refresh(force bool) {
	s.refreshing.Lock()
	defer s.refreshing.Unlock()
	if _, ok := s.peek(); ok && !force {
		return // collected while waiting for the lock
	}

	value := s.fetch()
	s.mu.Lock()
	s.value, s.ready = value, true
	s.mu.Unlock()
	if s.onStore != nil {
		s.onStore(value)
	}
}
