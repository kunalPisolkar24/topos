package db_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/db"
)

func TestConnectAppliesPoolTimeouts(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	start := time.Now()
	_, err := db.Connect(ctx, "mongodb://127.0.0.1:1", "chats", db.PoolConfig{
		ConnectTimeout:         100 * time.Millisecond,
		ServerSelectionTimeout: 100 * time.Millisecond,
	})
	if err == nil {
		t.Fatal("Connect = nil error, want server selection to fail against a closed port")
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Errorf("Connect took %v, want the 100ms pool timeouts to bind well before the driver default", elapsed)
	}
}

func TestConnectZeroPoolLeavesSelectionToCallerContext(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, err := db.Connect(ctx, "mongodb://127.0.0.1:1", "chats", db.PoolConfig{})
	if err == nil {
		t.Fatal("Connect = nil error, want the caller context to fail against a closed port")
	}
	if !strings.Contains(err.Error(), "context deadline exceeded") {
		t.Errorf("Connect error = %v, want the caller context to be the binding limit", err)
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Errorf("Connect took %v, want the 300ms caller context to bind promptly", elapsed)
	}
}
