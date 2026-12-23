package cache_test

import (
	"context"
	"go.uber.org/zap"
	"testing"
	"time"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/client"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/detectAI/services/users/tests/integration/support"
)

func TestMain(m *testing.M) {
	support.Main(m)
}

func TestStoreRoundTrip(t *testing.T) {
	fixture := support.Redis(t)
	support.FlushRedis(t, fixture.Client)
	ctx := context.Background()
	store := fixture.Plane.Store

	var decoded string
	found, err := store.Get(ctx, "missing", &decoded)
	if err != nil || found {
		t.Fatalf("Get missing = (%v, %v), want miss", found, err)
	}

	if err := store.Set(ctx, "greeting", "hello", time.Minute); err != nil {
		t.Fatalf("Set: %v", err)
	}
	found, err = store.Get(ctx, "greeting", &decoded)
	if err != nil || !found || decoded != "hello" {
		t.Fatalf("Get = (%q, %v, %v), want hello hit", decoded, found, err)
	}

	if err := store.Delete(ctx, "greeting"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	found, err = store.Get(ctx, "greeting", &decoded)
	if err != nil || found {
		t.Fatalf("Get after delete = (%v, %v), want miss", found, err)
	}
}

func TestLimiterExhausts(t *testing.T) {
	fixture := support.Redis(t)
	support.FlushRedis(t, fixture.Client)
	ctx := context.Background()
	limiter := fixture.Plane.Limiter

	for i := 0; i < 2; i++ {
		decision, err := limiter.Consume(ctx, "user-1", "write", 2)
		if err != nil || !decision.Allowed {
			t.Fatalf("Consume %d = (%+v, %v), want allowed", i, decision, err)
		}
	}
	decision, err := limiter.Consume(ctx, "user-1", "write", 2)
	if err != nil || decision.Allowed {
		t.Fatalf("third Consume = (%+v, %v), want refused", decision, err)
	}

	other, err := limiter.Consume(ctx, "user-2", "write", 2)
	if err != nil || !other.Allowed {
		t.Fatalf("other identity Consume = (%+v, %v), want allowed", other, err)
	}
}

func TestLockAcquireReleaseAndExecute(t *testing.T) {
	fixture := support.Redis(t)
	support.FlushRedis(t, fixture.Client)
	ctx := context.Background()
	locker := fixture.Plane.Locker

	token, err := locker.Acquire(ctx, "resource-1", time.Minute)
	if err != nil || token == "" {
		t.Fatalf("Acquire = (%q, %v), want token", token, err)
	}
	if _, err := locker.Acquire(ctx, "resource-1", time.Minute); err == nil {
		t.Fatal("second Acquire succeeded while held, want error")
	}
	if err := locker.Release(ctx, "resource-1", token); err != nil {
		t.Fatalf("Release: %v", err)
	}

	ran := false
	_, err = lock.Execute(ctx, locker, "resource-2", lock.NewPolicy(time.Minute), zap.NewNop(), func(context.Context) (struct{}, error) {
		ran = true
		return struct{}{}, nil
	})
	if err != nil || !ran {
		t.Fatalf("Execute = (%v, ran=%v), want ran without error", err, ran)
	}
}

func TestClientConnectPingDisconnect(t *testing.T) {
	fixture := support.Redis(t)
	ctx := context.Background()

	client, err := client.Connect(ctx, fixture.Endpoint, client.PoolConfig{})
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	if client.Raw() == nil {
		t.Fatal("Raw() = nil, want go-redis client")
	}
	if err := client.Ping(ctx); err != nil {
		t.Fatalf("Ping: %v", err)
	}
	if err := client.Disconnect(ctx); err != nil {
		t.Fatalf("Disconnect: %v", err)
	}
}

func TestStoreCorruptValueErrors(t *testing.T) {
	fixture := support.Redis(t)
	support.FlushRedis(t, fixture.Client)
	ctx := context.Background()

	if err := fixture.Client.Set(ctx, "corrupt", "not-json", 0).Err(); err != nil {
		t.Fatalf("seed corrupt value: %v", err)
	}
	var decoded struct {
		Name string `json:"name"`
	}
	found, err := fixture.Plane.Store.Get(ctx, "corrupt", &decoded)
	if err != nil || found {
		t.Fatalf("Get corrupt value = (%v, %v), want treated as miss without error", found, err)
	}
}

func TestLockWrongTokenDoesNotRelease(t *testing.T) {
	fixture := support.Redis(t)
	support.FlushRedis(t, fixture.Client)
	ctx := context.Background()

	token, err := fixture.Plane.Locker.Acquire(ctx, "resource-x", time.Minute)
	if err != nil {
		t.Fatalf("Acquire: %v", err)
	}
	if err := fixture.Plane.Locker.Release(ctx, "resource-x", "wrong-token"); err != nil {
		t.Fatalf("Release wrong token: %v", err)
	}
	if _, err := fixture.Plane.Locker.Acquire(ctx, "resource-x", time.Minute); err == nil {
		t.Fatal("second Acquire succeeded after wrong-token release, want held")
	}
	if err := fixture.Plane.Locker.Release(ctx, "resource-x", token); err != nil {
		t.Fatalf("Release correct token: %v", err)
	}
	if _, err := fixture.Plane.Locker.Acquire(ctx, "resource-x", time.Minute); err != nil {
		t.Fatalf("Acquire after release: %v", err)
	}
}

func TestStoreSetEncodeErrorAndZeroTTL(t *testing.T) {
	fixture := support.Redis(t)
	support.FlushRedis(t, fixture.Client)
	ctx := context.Background()

	if err := fixture.Plane.Store.Set(ctx, "bad", make(chan int), time.Minute); err == nil {
		t.Fatal("Set unmarshalable value succeeded, want encode error")
	}

	if err := fixture.Plane.Store.Set(ctx, "forever", "v", 0); err != nil {
		t.Fatalf("Set with zero TTL: %v", err)
	}
	var got string
	found, err := fixture.Plane.Store.Get(ctx, "forever", &got)
	if err != nil || !found || got != "v" {
		t.Fatalf("Get zero-TTL value = (%q, %v, %v), want hit", got, found, err)
	}
}

func TestCacheCancelledContexts(t *testing.T) {
	fixture := support.Redis(t)
	ctx := context.Background()

	cancelled, cancel := context.WithCancel(ctx)
	cancel()

	var decoded string
	if _, err := fixture.Plane.Store.Get(cancelled, "forever", &decoded); err == nil {
		t.Fatal("Get with cancelled ctx succeeded, want error")
	}
	if err := fixture.Plane.Store.Delete(cancelled, "forever"); err == nil {
		t.Fatal("Delete with cancelled ctx succeeded, want error")
	}
	if _, err := fixture.Plane.Locker.Acquire(cancelled, "k", time.Minute); err == nil {
		t.Fatal("Acquire with cancelled ctx succeeded, want error")
	}
	if _, err := fixture.Plane.Limiter.Consume(cancelled, "id", "write", 10); err == nil {
		t.Fatal("Consume with cancelled ctx succeeded, want error")
	}
}

func TestLockCancelledContext(t *testing.T) {
	fixture := support.Redis(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := fixture.Plane.Locker.Acquire(ctx, "resource-cancel", time.Minute); err == nil {
		t.Fatal("Acquire with cancelled ctx succeeded, want error")
	}
}

func TestStoreSetCancelledContext(t *testing.T) {
	fixture := support.Redis(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := fixture.Plane.Store.Set(ctx, "k", "v", time.Minute); err == nil {
		t.Fatal("Set with cancelled ctx succeeded, want error")
	}
}

func TestLockCancelledContexts(t *testing.T) {
	fixture := support.Redis(t)
	ctx := context.Background()

	token, err := fixture.Plane.Locker.Acquire(ctx, "resource-cancel-release", time.Minute)
	if err != nil {
		t.Fatalf("Acquire: %v", err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if err := fixture.Plane.Locker.Release(cancelled, "resource-cancel-release", token); err == nil {
		t.Fatal("Release with cancelled ctx succeeded, want error")
	}
	if err := fixture.Plane.Locker.Release(ctx, "resource-cancel-release", token); err != nil {
		t.Fatalf("Release after cancelled attempt: %v", err)
	}
}
