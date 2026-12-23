package coalescer_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/coalescer"
)

func TestCoalesceSharesOneCall(t *testing.T) {
	group := coalescer.NewFlightGroup()
	var calls atomic.Int32
	started := make(chan struct{})
	release := make(chan struct{})
	fn := func(context.Context) (string, error) {
		if calls.Add(1) == 1 {
			close(started)
		}
		<-release
		return "value", nil
	}

	results := make(chan string, 2)
	for i := 0; i < 2; i++ {
		go func() {
			value, err := coalescer.Coalesce(group, context.Background(), "key", fn)
			if err != nil {
				results <- "err:" + err.Error()
				return
			}
			results <- value
		}()
	}
	<-started
	time.Sleep(50 * time.Millisecond)
	close(release)

	for i := 0; i < 2; i++ {
		if got := <-results; got != "value" {
			t.Fatalf("result %d = %q, want value", i, got)
		}
	}
	if calls.Load() != 1 {
		t.Fatalf("fn calls = %d, want 1 coalesced", calls.Load())
	}
}

func TestCoalescePropagatesError(t *testing.T) {
	group := coalescer.NewFlightGroup()
	boom := errors.New("boom")
	_, err := coalescer.Coalesce(group, context.Background(), "k", func(context.Context) (string, error) {
		return "", boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("Coalesce error = %v, want boom", err)
	}
}

func TestCoalesceContextCancelWhileWaiting(t *testing.T) {
	group := coalescer.NewFlightGroup()
	release := make(chan struct{})
	defer close(release)
	fn := func(context.Context) (string, error) {
		<-release
		return "late", nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(30 * time.Millisecond)
		cancel()
	}()
	if _, err := coalescer.Coalesce(group, ctx, "k", fn); !errors.Is(err, context.Canceled) {
		t.Fatalf("Coalesce cancelled error = %v, want context.Canceled", err)
	}
}

type stubCoalescer struct {
	value any
	err   error
}

func (s stubCoalescer) Do(context.Context, string, func(context.Context) (any, error)) (any, error) {
	return s.value, s.err
}

func TestCoalesceTypeMismatch(t *testing.T) {
	stub := stubCoalescer{value: "string-value"}
	if _, err := coalescer.Coalesce(stub, context.Background(), "k", func(context.Context) (int, error) {
		return 42, nil
	}); err == nil {
		t.Fatal("Coalesce type mismatch succeeded, want error")
	}
}
