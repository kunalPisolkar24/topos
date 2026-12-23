package client_test

import (
	"context"
	"testing"
	"time"

	driver "github.com/redis/go-redis/v9"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/client"
)

func TestNewRejectsBadEndpoint(t *testing.T) {
	if _, err := client.New("://bad", client.PoolConfig{}); err == nil {
		t.Fatal("New(bad url) succeeded, want error")
	}
}

func TestNewClosedPortPingFails(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, err := client.New("redis://127.0.0.1:1", client.PoolConfig{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer func() { _ = conn.Disconnect(ctx) }()
	if err := conn.Ping(ctx); err == nil {
		t.Fatal("Ping(closed port) succeeded, want error")
	}
}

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

func TestNewUnreachableRedissPingFails(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := client.New("rediss://127.0.0.1:1", client.PoolConfig{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer func() { _ = conn.Disconnect(ctx) }()
	if err := conn.Ping(ctx); err == nil {
		t.Fatal("Ping = nil error, want a failure against a closed port")
	}
}

func TestNewAppliesPoolConfig(t *testing.T) {
	pool := client.PoolConfig{
		PoolSize:        7,
		MinIdleConns:    3,
		PoolTimeout:     2 * time.Second,
		DialTimeout:     9 * time.Second,
		ReadTimeout:     4 * time.Second,
		WriteTimeout:    6 * time.Second,
		ConnMaxIdleTime: 11 * time.Minute,
	}
	conn, err := client.New("redis://127.0.0.1:6379", pool)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer func() { _ = conn.Disconnect(context.Background()) }()

	raw, ok := conn.Raw().(*driver.Client)
	if !ok {
		t.Fatalf("Raw() = %T, want *driver.Client", conn.Raw())
	}
	opts := raw.Options()
	if opts.PoolSize != pool.PoolSize || opts.MinIdleConns != pool.MinIdleConns ||
		opts.PoolTimeout != pool.PoolTimeout || opts.DialTimeout != pool.DialTimeout ||
		opts.ReadTimeout != pool.ReadTimeout || opts.WriteTimeout != pool.WriteTimeout ||
		opts.ConnMaxIdleTime != pool.ConnMaxIdleTime {
		t.Fatalf("applied pool = %+v options, want %+v", opts, pool)
	}
	if !opts.ContextTimeoutEnabled {
		t.Fatal("ContextTimeoutEnabled = false, want true")
	}
}
