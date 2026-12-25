package decorator_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/coalescer"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/decorator"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/keys"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
)

type fakeStore struct {
	values map[string][]byte
	getErr error
}

func newFakeStore() *fakeStore { return &fakeStore{values: map[string][]byte{}} }

func (f *fakeStore) Get(_ context.Context, key string, into any) (bool, error) {
	if f.getErr != nil {
		return false, f.getErr
	}
	raw, ok := f.values[key]
	if !ok {
		return false, nil
	}
	return true, json.Unmarshal(raw, into)
}

func (f *fakeStore) Set(_ context.Context, key string, value any, _ time.Duration) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	f.values[key] = raw
	return nil
}

func (f *fakeStore) Delete(_ context.Context, ks ...string) error {
	for _, key := range ks {
		delete(f.values, key)
	}
	return nil
}

type noopLocker struct{}

func (noopLocker) Acquire(context.Context, string, time.Duration) (string, error) {
	return "noop", nil
}

func (noopLocker) Release(context.Context, string, string) error { return nil }

type recordingTelemetry struct {
	observability.NullTelemetry
	ops []string
}

func (r *recordingTelemetry) RecordCacheOp(operation string, result observability.CacheResult, _ time.Duration) {
	r.ops = append(r.ops, operation+":"+string(result))
}

func testBase(store *fakeStore, telemetry observability.Telemetry) decorator.Base {
	return decorator.New(decorator.Config{
		Store:        store,
		Locker:       noopLocker{},
		Policy:       lock.NewPolicy(time.Minute),
		Flights:      coalescer.NewFlightGroup(),
		QueryTimeout: time.Second,
		Telemetry:    telemetry,
	}, decorator.Operations{
		Get:               "get",
		Negative:          "negative",
		Put:               "put",
		Invalidate:        "invalidate",
		InvalidateWarning: "cache: invalidation failed",
	})
}

func TestNewDefaultsLogger(t *testing.T) {
	base := decorator.New(decorator.Config{}, decorator.Operations{})
	if base.Logger == nil {
		t.Fatal("Logger = nil, want zap.NewNop default")
	}
}

func TestTryGetHitMissAndRejected(t *testing.T) {
	ctx := context.Background()
	store := newFakeStore()
	telemetry := &recordingTelemetry{}
	base := testBase(store, telemetry)
	if err := store.Set(ctx, "k", "v", time.Minute); err != nil {
		t.Fatal(err)
	}

	var value string
	got, ok, err := decorator.TryGet(ctx, &base, base.Ops.Get, "k", &value, func(v string) bool { return v == "v" })
	if err != nil || !ok || got != "v" {
		t.Fatalf("TryGet hit = (%q, %v, %v), want (v, true, nil)", got, ok, err)
	}

	value = ""
	if _, ok, err := decorator.TryGet(ctx, &base, base.Ops.Get, "absent", &value, nil); err != nil || ok {
		t.Fatalf("TryGet absent = (ok=%v, err=%v), want (false, nil)", ok, err)
	}
	if _, ok, err := decorator.TryGet(ctx, &base, base.Ops.Get, "k", &value, func(v string) bool { return v == "other" }); err != nil || ok {
		t.Fatalf("TryGet rejected = (ok=%v, err=%v), want (false, nil)", ok, err)
	}

	want := []string{"get:hit", "get:miss", "get:miss"}
	if len(telemetry.ops) != len(want) {
		t.Fatalf("recorded ops = %v, want %v", telemetry.ops, want)
	}
	for i := range want {
		if telemetry.ops[i] != want[i] {
			t.Fatalf("recorded ops = %v, want %v", telemetry.ops, want)
		}
	}
}

func TestTryGetStoreError(t *testing.T) {
	ctx := context.Background()
	store := newFakeStore()
	store.getErr = errors.New("store unavailable")
	telemetry := &recordingTelemetry{}
	base := testBase(store, telemetry)

	var value string
	_, ok, err := decorator.TryGet(ctx, &base, base.Ops.Get, "k", &value, nil)
	if err == nil || ok {
		t.Fatalf("TryGet error = (ok=%v, err=%v), want (false, error)", ok, err)
	}
	if len(telemetry.ops) != 1 || telemetry.ops[0] != "get:error" {
		t.Fatalf("recorded ops = %v, want [get:error]", telemetry.ops)
	}
}

func TestMissingAndMarkMissing(t *testing.T) {
	ctx := context.Background()
	store := newFakeStore()
	base := testBase(store, observability.NullTelemetry{})
	resource := keys.ChatResource("1")

	if base.Missing(ctx, resource) {
		t.Fatal("Missing = true before MarkMissing, want false")
	}
	base.MarkMissing(ctx, resource)
	if !base.Missing(ctx, resource) {
		t.Fatal("Missing = false after MarkMissing, want true")
	}

	if err := store.Set(ctx, keys.MissKey(resource), "other", time.Minute); err != nil {
		t.Fatal(err)
	}
	if base.Missing(ctx, resource) {
		t.Fatal("Missing = true for non-marker value, want false")
	}
}

func TestInvalidateKeysEmptyOperationRecordsNothing(t *testing.T) {
	ctx := context.Background()
	store := newFakeStore()
	if err := store.Set(ctx, "k", "v", time.Minute); err != nil {
		t.Fatal(err)
	}
	telemetry := &recordingTelemetry{}
	base := testBase(store, telemetry)
	base.Ops.Invalidate = ""

	base.InvalidateKeys(ctx, "k")
	if _, present := store.values["k"]; present {
		t.Fatal("key still present after Invalidate")
	}
	if len(telemetry.ops) != 0 {
		t.Fatalf("recorded ops = %v, want none for empty operation", telemetry.ops)
	}
}

func TestReadThroughNegativeShortCircuit(t *testing.T) {
	ctx := context.Background()
	store := newFakeStore()
	base := testBase(store, observability.NullTelemetry{})
	base.MarkMissing(ctx, "user:1")

	missErr := errors.New("not found")
	fetched := false
	_, err := decorator.ReadThrough(ctx, &base, "user:1", missErr,
		func(context.Context) (string, bool) { return "", false },
		func(context.Context) (string, error) { fetched = true; return "v", nil },
		func(context.Context, string) {},
		func(error) bool { return true },
	)
	if !errors.Is(err, missErr) {
		t.Fatalf("ReadThrough err = %v, want missErr", err)
	}
	if fetched {
		t.Fatal("fetch ran despite negative marker")
	}
}

func TestReadThroughFetchErrorMarksMissingWhenAsked(t *testing.T) {
	ctx := context.Background()
	base := testBase(newFakeStore(), observability.NullTelemetry{})
	boom := errors.New("fetch boom")

	_, err := decorator.ReadThrough(ctx, &base, "user:2", errors.New("not found"),
		func(context.Context) (string, bool) { return "", false },
		func(context.Context) (string, error) { return "", boom },
		func(context.Context, string) {},
		func(error) bool { return true },
	)
	if !errors.Is(err, boom) {
		t.Fatalf("ReadThrough err = %v, want boom", err)
	}
	if !base.Missing(ctx, "user:2") {
		t.Fatal("Missing = false after a markable fetch error, want the negative marker set")
	}
}

func TestReadThroughRechecksCacheAndMarkerInsideLock(t *testing.T) {
	ctx := context.Background()

	base := testBase(newFakeStore(), observability.NullTelemetry{})
	checks := 0
	fetched := false
	value, err := decorator.ReadThrough(ctx, &base, "user:3", errors.New("not found"),
		func(context.Context) (string, bool) {
			checks++
			if checks == 2 {
				return "filled", true
			}
			return "", false
		},
		func(context.Context) (string, error) { fetched = true; return "fetched", nil },
		func(context.Context, string) {},
		func(error) bool { return false },
	)
	if err != nil || value != "filled" {
		t.Fatalf("ReadThrough = (%q, %v), want the value filled by the lock winner", value, err)
	}
	if fetched {
		t.Fatal("fetch ran despite the in-lock cache hit")
	}

	base = testBase(newFakeStore(), observability.NullTelemetry{})
	recheckBase := &base
	missErr := errors.New("not found")
	checks = 0
	_, err = decorator.ReadThrough(ctx, &base, "user:4", missErr,
		func(context.Context) (string, bool) {
			checks++
			if checks == 1 {
				recheckBase.MarkMissing(ctx, "user:4")
			}
			return "", false
		},
		func(context.Context) (string, error) { return "fetched", nil },
		func(context.Context, string) {},
		func(error) bool { return false },
	)
	if !errors.Is(err, missErr) {
		t.Fatalf("ReadThrough err = %v, want missErr from the in-lock marker recheck", err)
	}
}
