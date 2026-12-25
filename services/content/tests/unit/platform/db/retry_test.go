package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/kunalPisolkar24/topos/services/content/internal/platform/db"
)

func TestConnectWithRetryStopsAtTheCallerBudget(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, err := db.ConnectWithRetry(ctx, "mongodb://127.0.0.1:1", "chats", db.PoolConfig{}, 10*time.Millisecond)
	if err == nil {
		t.Fatal("ConnectWithRetry = nil error, want the unreachable endpoint to fail")
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("ConnectWithRetry took %v, want the caller's budget to bound it", elapsed)
	}
}

func TestConnectWithRetryStopsOnACancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := db.ConnectWithRetry(ctx, "mongodb://127.0.0.1:1", "chats", db.PoolConfig{}, time.Hour)
	if err == nil {
		t.Fatal("ConnectWithRetry = nil error, want the cancelled context to stop the retry")
	}
}

func TestConnectRejectsAnUnparsableURI(t *testing.T) {
	if _, err := db.Connect(context.Background(), "://nope", "chats", db.PoolConfig{}); err == nil {
		t.Fatal("Connect = nil error, want the unparsable URI to fail")
	}
}

func TestConnectWithRetryWaitsBetweenAttemptsUntilCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(120 * time.Millisecond)
		cancel()
	}()

	start := time.Now()
	_, err := db.ConnectWithRetry(ctx, "://nope", "chats", db.PoolConfig{}, 5*time.Millisecond)
	if err == nil {
		t.Fatal("ConnectWithRetry = nil error, want the cancel to stop the retry loop")
	}
	if elapsed := time.Since(start); elapsed < 100*time.Millisecond {
		t.Errorf("ConnectWithRetry returned after %v, want it to wait out the interval until cancelled", elapsed)
	}
}
