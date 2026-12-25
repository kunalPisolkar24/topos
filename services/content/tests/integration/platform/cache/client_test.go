package cache_test

import (
	"context"
	"testing"
	"time"

	driver "github.com/redis/go-redis/v9"

	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/client"
	"github.com/kunalPisolkar24/topos/services/content/tests/integration/support"
)

func TestMain(m *testing.M) {
	support.Main(m)
}

func TestNewPingsAndDisconnects(t *testing.T) {
	conn := connectContainer(t)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := conn.Ping(ctx); err != nil {
		t.Fatalf("Ping: %v", err)
	}
	if err := conn.Disconnect(ctx); err != nil {
		t.Fatalf("Disconnect: %v", err)
	}
}

func TestPingFailsLoudOnUnreachable(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	conn, err := client.New("redis://127.0.0.1:1", client.PoolConfig{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := conn.Ping(ctx); err == nil {
		_ = conn.Disconnect(context.Background())
		t.Fatal("Ping = nil error, want a failure against a closed port")
	}
}

func connectContainer(t *testing.T) *client.Client {
	t.Helper()
	endpoint := support.Redis(t).Endpoint
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	conn, err := client.New(endpoint, client.PoolConfig{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := conn.Ping(ctx); err != nil {
		t.Fatalf("Ping: %v", err)
	}
	t.Cleanup(func() {
		disCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = conn.Disconnect(disCtx)
	})
	return conn
}

func testContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func rawClient(t *testing.T) *driver.Client {
	t.Helper()
	opts, err := driver.ParseURL(support.Redis(t).Endpoint)
	if err != nil {
		t.Fatalf("parse endpoint: %v", err)
	}
	client := driver.NewClient(opts)
	t.Cleanup(func() { _ = client.Close() })
	return client
}
