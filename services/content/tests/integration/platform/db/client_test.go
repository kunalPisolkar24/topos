package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/kunalPisolkar24/topos/services/content/internal/platform/db"
	"github.com/kunalPisolkar24/topos/services/content/tests/integration/support"
)

const testDatabase = "content_db_test"

func TestMain(m *testing.M) {
	support.Main(m)
}

func TestConnectPingsAndDisconnects(t *testing.T) {
	client := connectContainer(t)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Ping(ctx); err != nil {
		t.Fatalf("Ping: %v", err)
	}
	if err := client.Disconnect(ctx); err != nil {
		t.Fatalf("Disconnect: %v", err)
	}
}

func TestConnectFailsLoudOnUnreachable(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	client, err := db.Connect(ctx, "mongodb://127.0.0.1:1", testDatabase, db.PoolConfig{})
	if err == nil {
		_ = client.Disconnect(context.Background())
		t.Fatal("Connect = nil error, want a failure against a closed port")
	}
}

func connectContainer(t *testing.T) *db.Client {
	t.Helper()
	uri := support.Mongo(t).URI
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	client, err := db.Connect(ctx, uri, testDatabase, db.PoolConfig{})
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	t.Cleanup(func() {
		disCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = client.Disconnect(disCtx)
	})
	return client
}
