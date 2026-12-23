package setup_test

import (
	"context"
	"go.uber.org/zap"
	"testing"
	"time"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/client"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/limiter"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/setup"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/store"
)

func assertRedisPlane(t *testing.T, plane setup.Plane) {
	t.Helper()
	if _, ok := plane.Store.(*store.Redis); !ok {
		t.Fatalf("store = %T, want *store.Redis", plane.Store)
	}
	if _, ok := plane.Locker.(*lock.Redis); !ok {
		t.Fatalf("locker = %T, want *lock.Redis", plane.Locker)
	}
	if _, ok := plane.Limiter.(*limiter.Redis); !ok {
		t.Fatalf("limiter = %T, want *limiter.Redis", plane.Limiter)
	}
	if plane.Flights == nil {
		t.Fatal("flights = nil, want coalescer.FlightGroup")
	}
}

func TestNewReturnsRedisPlaneWhenRedisUnreachable(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	plane, disconnect, err := setup.New(ctx, "redis://127.0.0.1:1", client.PoolConfig{}, zap.NewNop())
	if err != nil {
		t.Fatalf("setup.New err = %v, want nil (redis down must not fail boot)", err)
	}
	defer func() { _ = disconnect(context.Background()) }()

	assertRedisPlane(t, plane)
}

func TestNewReturnsRedisPlaneWithCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	plane, disconnect, err := setup.New(ctx, "redis://127.0.0.1:1", client.PoolConfig{}, zap.NewNop())
	if err != nil {
		t.Fatalf("setup.New err = %v, want nil (diagnostic ping failure is not fatal)", err)
	}
	defer func() { _ = disconnect(context.Background()) }()

	assertRedisPlane(t, plane)
}

func TestNewFailsOnMalformedEndpoint(t *testing.T) {
	_, _, err := setup.New(context.Background(), "://bad", client.PoolConfig{}, zap.NewNop())
	if err == nil {
		t.Fatal("setup.New err = nil, want error for malformed endpoint")
	}
}
