package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/db"
	"github.com/kunalPisolkar24/detectAI/services/users/tests/integration/support"
)

func TestMain(m *testing.M) {
	support.Main(m)
}

func TestConnectPingDisconnect(t *testing.T) {
	fixture := support.Postgres(t)

	ctx := context.Background()
	client, err := db.Connect(ctx, fixture.DSN, db.PoolConfig{}, nil)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	if err := client.Ping(ctx); err != nil {
		t.Fatalf("Ping: %v", err)
	}
	if err := client.Disconnect(ctx); err != nil {
		t.Fatalf("Disconnect: %v", err)
	}
}

func TestMigrationsApplied(t *testing.T) {
	fixture := support.Postgres(t)
	ctx := context.Background()

	var usersExists bool
	err := fixture.Pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'users')").Scan(&usersExists)
	if err != nil {
		t.Fatalf("probe users table: %v", err)
	}
	if !usersExists {
		t.Fatal("users table missing; init migrations did not run")
	}

	var consumeExists bool
	err = fixture.Pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pg_proc WHERE proname = 'usage_consume')").Scan(&consumeExists)
	if err != nil {
		t.Fatalf("probe usage_consume: %v", err)
	}
	if !consumeExists {
		t.Fatal("usage_consume function missing; init migrations did not run")
	}
}

func TestDisconnectHonoursContextWhileConnCheckedOut(t *testing.T) {
	fixture := support.Postgres(t)
	ctx := context.Background()

	client, err := db.Connect(ctx, fixture.DSN, db.PoolConfig{}, nil)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	conn, err := client.Pool().Acquire(ctx)
	if err != nil {
		t.Fatalf("Acquire: %v", err)
	}
	defer conn.Release()

	shortCtx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancel()
	if err := client.Disconnect(shortCtx); err == nil {
		t.Fatal("Disconnect with checked-out conn and short ctx succeeded, want ctx error")
	}
}

func TestConnectAppliesPoolConfig(t *testing.T) {
	fixture := support.Postgres(t)
	ctx := context.Background()

	client, err := db.Connect(ctx, fixture.DSN, db.PoolConfig{
		MaxConns:          7,
		MinIdleConns:      3,
		MaxConnIdleTime:   29 * time.Minute,
		MaxConnLifetime:   59 * time.Minute,
		HealthCheckPeriod: 2 * time.Minute,
		ConnectTimeout:    9 * time.Second,
	}, nil)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer func() { _ = client.Disconnect(ctx) }()

	cfg := client.Pool().Config()
	if cfg.MaxConns != 7 || cfg.MinIdleConns != 3 ||
		cfg.MaxConnIdleTime != 29*time.Minute || cfg.MaxConnLifetime != 59*time.Minute ||
		cfg.HealthCheckPeriod != 2*time.Minute || cfg.ConnConfig.ConnectTimeout != 9*time.Second {
		t.Fatalf("applied pool config = max %d minIdle %d idle %s lifetime %s health %s connect %s, want 7/3/29m/59m/2m/9s",
			cfg.MaxConns, cfg.MinIdleConns, cfg.MaxConnIdleTime, cfg.MaxConnLifetime, cfg.HealthCheckPeriod, cfg.ConnConfig.ConnectTimeout)
	}
}

func TestConnectClosedPortFails(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := db.Connect(ctx, "postgres://users:password@127.0.0.1:1/users_db?sslmode=disable", db.PoolConfig{}, nil); err == nil {
		t.Fatal("Connect to closed port succeeded, want ping error")
	}
}
