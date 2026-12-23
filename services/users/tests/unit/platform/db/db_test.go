package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/db"
)

func TestConnectBadDSN(t *testing.T) {
	if _, err := db.Connect(context.Background(), "://bad", db.PoolConfig{}, nil); err == nil {
		t.Fatal("Connect with bad DSN succeeded, want error")
	}
}

func TestConnectWithRetryHonoursContext(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	dsn := "postgres://users:password@127.0.0.1:1/users_db?sslmode=disable"
	if _, err := db.ConnectWithRetry(ctx, dsn, db.PoolConfig{}, 10*time.Millisecond, nil); err == nil {
		t.Fatal("ConnectWithRetry against closed port succeeded, want context error")
	}
}
