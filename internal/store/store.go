package store

import (
	"context"
	"errors"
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
	mu    sync.Mutex
	store map[string]Value
}

type Arguments struct { // for optional arguments
	cmd  string
	time int
}

func NewStore() *Store {
	return &Store{store: make(map[string]Value)}
}

func (s *Store) SET(ctx context.Context, key string, value string, args Arguments) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if args.cmd == "" {
		val := Value{value: value} // no value == no expiration
		s.store[key] = val
		return nil
	}

	switch {
	case args.cmd == "ex":
		if args.time <= 0 {
			return ErrInvlaidTime
		}
		expire := time.Now().Add(time.Duration(args.time) * time.Second)
		val := Value{value: value, expiry: expire}
		s.store[key] = val
		return nil

	case args.cmd == "px":
		if args.time <= 0 {
			return ErrInvlaidTime
		}
		expire := time.Now().Add(time.Duration(args.time) * time.Millisecond)
		val := Value{value: value, expiry: expire}
		s.store[key] = val
		return nil

	case args.cmd == "nx": // if not exists
		v, exists := s.store[key]
		expired := v.expried()

		if exists && !expired {
			return ErrKeyExsits
		}

		val := Value{value: value}
		s.store[key] = val
		return nil

	case args.cmd == "xx": // if exists
		v, exists := s.store[key]

		if !exists {
			return ErrKeyNotExist
		}

		expired := v.expried()
		if expired {
			delete(s.store, key)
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
	s.mu.Lock()
	defer s.mu.Unlock()

	val, exists := s.store[key]

	if !exists {
		return "", ErrKeyNotExist
	}

	expired := val.expried()
	if expired {
		delete(s.store, key)
		return "", ErrKeyNotExist
	}

	return val.value, nil
}

func (v Value) expried() bool {
	return !v.expiry.IsZero() && time.Now().After(v.expiry)
}
