package store

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"testing"
	"time"
)

func TestSetGet(t *testing.T) {
	s := NewStore()
	ctx := context.Background()

	if err := s.SET(ctx, "foo", "bar", Arguments{}); err != nil {
		t.Fatalf("SET: unexpected error: %v", err)
	}
	got, err := s.GET(ctx, "foo")
	if err != nil {
		t.Fatalf(`GET: unexpected error : %v`, err)
	}
	if got != "bar" {
		t.Errorf("GET = %q, want %q", got, "bar")
	}
}

func TestGetMissingKey(t *testing.T) {
	s := NewStore()
	_, err := s.GET(context.Background(), "nope")
	if !errors.Is(err, ErrKeyNotExist) {
		t.Errorf("err = %v, want ErrKeyNotExist", err)
	}
}

func TestSetOptions(t *testing.T) {
	tests := []struct {
		name    string
		preset  bool
		args    Arguments
		wantErr error
	}{
		{"nx on new key", false, Arguments{cmd: "nx"}, nil},
		{"nx on existing key", true, Arguments{cmd: "nx"}, ErrKeyExsits},
		{"xx on existing key", true, Arguments{cmd: "xx"}, nil},
		{"xx on new key", false, Arguments{cmd: "xx"}, ErrKeyNotExist},
		{"xx on missing key", false, Arguments{cmd: "xx"}, ErrKeyNotExist},
		{"ex zero time", false, Arguments{cmd: "ex", time: 0}, ErrInvlaidTime},
		{"px negative", false, Arguments{cmd: "px", time: -5}, ErrInvlaidTime},
		{"unknown option", false, Arguments{cmd: "zz"}, ErrSyntax},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewStore()
			ctx := context.Background()
			if tt.preset {
				s.SET(ctx, "k", "old", Arguments{})
			}
			err := s.SET(ctx, "k", "v", tt.args)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestExpireValue(t *testing.T) {
	s := NewStore()
	ctx := context.Background()

	s.SET(ctx, "k", "v", Arguments{cmd: "px", time: 50})

	if _, err := s.GET(ctx, "k"); err != nil {
		t.Fatalf("key should exist before expiry: %v", err)
	}
	time.Sleep(60 * time.Millisecond)
	if _, err := s.GET(ctx, "k"); !errors.Is(err, ErrKeyNotExist) {
		t.Errorf("after expiry err = %v, want ErrKeyNotExist", err)
	}
}

func TestConcurrentAccess(t *testing.T) {
	s := NewStore()
	ctx := context.Background()

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			key := fmt.Sprintf("key-%d", id)
			for j := 0; j < 1000; j++ {
				v := strconv.Itoa(j)
				s.SET(ctx, key, v, Arguments{})
				got, err := s.GET(ctx, key)
				if err != nil || got != v {
					t.Errorf("goroutine %d: GET = %q, %v; want %q", id, got, err, v)
					return
				}
			}
		}(i)
	}

	wg.Wait()
}

func TestExpiredReadsRace(t *testing.T) {
	s := NewStore()
	ctx := context.Background()
	for i := 0; i < 1000; i++ {
		s.SET(ctx, fmt.Sprintf("k%d", i), "v", Arguments{cmd: "px", time: 1})
	}
	time.Sleep(5 * time.Millisecond) // now every key is expired

	start := make(chan struct{})
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start // all goroutines start together
			for i := 0; i < 1000; i++ {
				s.GET(ctx, fmt.Sprintf("k%d", i)) // reads only, no SETs
			}
		}()
	}
	close(start)
	wg.Wait()
}
