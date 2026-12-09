package store

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"
)

var (
	ErrKeyNotExist = errors.New("key not exists in store")
	ErrKeyExsits   = errors.New("key already exists")
	ErrSyntax      = errors.New("syntax error")
	ErrInvlaidTime = errors.New("inlvaid expire time")
)

type Value struct {
	value  string
	expiry time.Time
}

type Store struct {
	mu    sync.RWMutex
	store map[string]Value

	cleanupInterval time.Duration
	stopCleanup     chan struct{}
	once            sync.Once
}

type Arguments struct { // for optional arguments
	Cmd  string
	Time int
}

func NewStore() *Store {
	st := &Store{
		store:           make(map[string]Value),
		cleanupInterval: time.Minute,
		stopCleanup:     make(chan struct{}),
	}

	go st.cleanupLoop()

	return st
}

func (s *Store) SET(ctx context.Context, key string, value string, args Arguments) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if args.Cmd == "" {
		val := Value{value: value} // no value == no expiration
		s.store[key] = val
		return nil
	}

	switch {
	case strings.EqualFold(args.Cmd, "EX"):
		if args.Time <= 0 {
			return ErrInvlaidTime
		}
		expire := time.Now().Add(time.Duration(args.Time) * time.Second)
		val := Value{value: value, expiry: expire}
		s.store[key] = val
		return nil

	case strings.EqualFold(args.Cmd, "PX"):
		if args.Time <= 0 {
			return ErrInvlaidTime
		}
		expire := time.Now().Add(time.Duration(args.Time) * time.Millisecond)
		val := Value{value: value, expiry: expire}
		s.store[key] = val
		return nil

	case strings.EqualFold(args.Cmd, "NX"): // if not exists
		_, exists := look(s, key)

		if exists {
			return ErrKeyExsits
		}

		val := Value{value: value}
		s.store[key] = val
		return nil

	case strings.EqualFold(args.Cmd, "XX"): // if exists
		_, exists := look(s, key)

		if !exists {
			return ErrKeyNotExist
		}

		val := Value{value: value}
		s.store[key] = val
		return nil

	default:
		return ErrSyntax
	}
}

func (s *Store) GET(ctx context.Context, key string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	val, exists := s.store[key]

	if !exists || val.expired() {
		return "", ErrKeyNotExist
	}

	return val.value, nil
}

func (s *Store) DEL(ctx context.Context, keys []string) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	count := 0
	for _, key := range keys {
		_, exists := look(s, key)

		if exists {
			count += 1
			delete(s.store, key)
		}
	}

	return count
}

func (s *Store) EXISTS(ctx context.Context, keys []string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	count := 0
	for _, key := range keys {
		val, exists := s.store[key]
		if exists && !val.expired() {
			count += 1
		}
	}

	return count
}

// to prevent memory leak
func (s *Store) cleanupLoop() {
	ticker := time.NewTicker(s.cleanupInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.cleanup()
		case <-s.stopCleanup:
			return
		}
	}
}

func (s *Store) cleanup() {
	s.mu.Lock()
	defer s.mu.Unlock()

	for key, val := range s.store {
		if val.expired() {
			delete(s.store, key)
		}
	}
}

// to stop cleanup goroutines
func (s *Store) Stop() {
	s.once.Do(func() {
		close(s.stopCleanup)
	})
}

func look(s *Store, key string) (Value, bool) {
	val, exists := s.store[key]
	expired := val.expired()

	if !exists {
		return Value{}, false
	}

	if expired {
		delete(s.store, key)
		return Value{}, false
	}

	return val, true
}

func (v Value) expired() bool {
	return !v.expiry.IsZero() && time.Now().After(v.expiry)
}
