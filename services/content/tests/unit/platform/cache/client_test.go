package cache_test

import (
	"context"
	"testing"
	"time"

	driver "github.com/redis/go-redis/v9"

	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/client"
)

func TestNewSelectsStandaloneClientForRedisScheme(t *testing.T) {
	conn, err := client.New("redis://127.0.0.1:6379", client.PoolConfig{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer func() { _ = conn.Disconnect(context.Background()) }()

	if _, ok := conn.Raw().(*driver.Client); !ok {
		t.Fatalf("Raw() = %T, want *driver.Client for a redis:// endpoint", conn.Raw())
	}
}

func TestNewSelectsClusterClientForRedissScheme(t *testing.T) {
	conn, err := client.New("rediss://127.0.0.1:6379", client.PoolConfig{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer func() { _ = conn.Disconnect(context.Background()) }()

	if _, ok := conn.Raw().(*driver.ClusterClient); !ok {
		t.Fatalf("Raw() = %T, want *driver.ClusterClient for a rediss:// endpoint", conn.Raw())
	}
}

func TestPingFailsLoudOnUnreachableRediss(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := client.New("rediss://127.0.0.1:1", client.PoolConfig{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := conn.Ping(ctx); err == nil {
		_ = conn.Disconnect(context.Background())
		t.Fatal("Ping = nil error, want a failure against a closed port")
	}
}

var testPool = client.PoolConfig{
	PoolSize:        7,
	MinIdleConns:    3,
	PoolTimeout:     2 * time.Second,
	DialTimeout:     9 * time.Second,
	ReadTimeout:     4 * time.Second,
	WriteTimeout:    6 * time.Second,
	ConnMaxIdleTime: 11 * time.Minute,
}

func TestNewAppliesPoolConfig(t *testing.T) {
	conn, err := client.New("redis://127.0.0.1:6379", testPool)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer func() { _ = conn.Disconnect(context.Background()) }()

	raw, ok := conn.Raw().(*driver.Client)
	if !ok {
		t.Fatalf("Raw() = %T, want *driver.Client", conn.Raw())
	}
	opts := raw.Options()
	if opts.PoolSize != testPool.PoolSize || opts.MinIdleConns != testPool.MinIdleConns ||
		opts.PoolTimeout != testPool.PoolTimeout || opts.DialTimeout != testPool.DialTimeout ||
		opts.ReadTimeout != testPool.ReadTimeout || opts.WriteTimeout != testPool.WriteTimeout ||
		opts.ConnMaxIdleTime != testPool.ConnMaxIdleTime {
		t.Fatalf("applied pool = %+v options, want %+v", opts, testPool)
	}
	if !opts.ContextTimeoutEnabled {
		t.Fatal("ContextTimeoutEnabled = false, want true")
	}
}

func TestNewAppliesPoolConfigToClusterClient(t *testing.T) {
	conn, err := client.New("rediss://127.0.0.1:6379", testPool)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer func() { _ = conn.Disconnect(context.Background()) }()

	raw, ok := conn.Raw().(*driver.ClusterClient)
	if !ok {
		t.Fatalf("Raw() = %T, want *driver.ClusterClient", conn.Raw())
	}
	opts := raw.Options()
	if opts.PoolSize != testPool.PoolSize || opts.MinIdleConns != testPool.MinIdleConns ||
		opts.PoolTimeout != testPool.PoolTimeout || opts.DialTimeout != testPool.DialTimeout ||
		opts.ReadTimeout != testPool.ReadTimeout || opts.WriteTimeout != testPool.WriteTimeout ||
		opts.ConnMaxIdleTime != testPool.ConnMaxIdleTime {
		t.Fatalf("applied cluster pool = %+v options, want %+v", opts, testPool)
	}
}
