package cache_test

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	paymentmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/payments"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/coalescer"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/keys"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	paymentscache "github.com/kunalPisolkar24/detectAI/services/users/internal/services/payments/cache"
)

type fakeStore struct {
	mu              sync.Mutex
	values          map[string][]byte
	getErr          error
	setErr          error
	deleteErr       error
	missesRemaining int
}

func newFakeStore() *fakeStore { return &fakeStore{values: map[string][]byte{}} }

func (f *fakeStore) Get(_ context.Context, key string, into any) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.getErr != nil {
		return false, f.getErr
	}
	if f.missesRemaining > 0 {
		f.missesRemaining--
		return false, nil
	}
	raw, ok := f.values[key]
	if !ok {
		return false, nil
	}
	return true, json.Unmarshal(raw, into)
}

func (f *fakeStore) Set(_ context.Context, key string, value any, _ time.Duration) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.setErr != nil {
		return f.setErr
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	f.values[key] = raw
	return nil
}

func (f *fakeStore) Delete(_ context.Context, keysToDelete ...string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.deleteErr != nil {
		return f.deleteErr
	}
	for _, key := range keysToDelete {
		delete(f.values, key)
	}
	return nil
}

func (f *fakeStore) has(key string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	_, ok := f.values[key]
	return ok
}

type fakeLister struct {
	subs  []paymentmodels.PaymentSubscription
	err   error
	calls int
}

func (f *fakeLister) ListPaymentSubscriptionsForUser(context.Context, uuid.UUID) ([]paymentmodels.PaymentSubscription, error) {
	f.calls++
	return f.subs, f.err
}

func newCached(store *fakeStore, lister *fakeLister) *paymentscache.CachedSubscriptions {
	return paymentscache.NewCachedSubscriptions(paymentscache.Dependencies{
		Repo: lister, Store: store, Locker: lock.Null{}, Policy: lock.NewPolicy(time.Minute),
		QueryTimeout: 3 * time.Second, Flights: coalescer.NewFlightGroup(), Telemetry: observability.NullTelemetry{},
	})
}

func dataKey(userID uuid.UUID) string {
	return keys.DataKey(keys.SubscriptionResource(userID.String()))
}

func seedSub(id string) paymentmodels.PaymentSubscription {
	return paymentmodels.PaymentSubscription{Environment: "production", SubscriptionID: id, Status: "active"}
}

func TestMissFetchesPutsThenHits(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	store := newFakeStore()
	lister := &fakeLister{subs: []paymentmodels.PaymentSubscription{seedSub("sub_1")}}
	cached := newCached(store, lister)

	subs, err := cached.ListPaymentSubscriptionsForUser(ctx, userID)
	if err != nil || len(subs) != 1 || subs[0].SubscriptionID != "sub_1" {
		t.Fatalf("first list = (%v, %v), want sub_1", subs, err)
	}
	if !store.has(dataKey(userID)) {
		t.Fatal("subscriptions were not put into the cache")
	}

	subs, err = cached.ListPaymentSubscriptionsForUser(ctx, userID)
	if err != nil || len(subs) != 1 || lister.calls != 1 {
		t.Fatalf("second list = (%v, %v) calls=%d, want cache hit without refetch", subs, err, lister.calls)
	}
}

func TestInnerLockHitSkipsFetch(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	store := newFakeStore()
	store.values[dataKey(userID)] = []byte(`{"v":1,"subscriptions":[{"Environment":"production","SubscriptionID":"sub_9","Status":"active"}]}`)
	store.missesRemaining = 1
	lister := &fakeLister{subs: []paymentmodels.PaymentSubscription{seedSub("sub_1")}}
	cached := newCached(store, lister)

	subs, err := cached.ListPaymentSubscriptionsForUser(ctx, userID)
	if err != nil || len(subs) != 1 || subs[0].SubscriptionID != "sub_9" {
		t.Fatalf("list = (%v, %v), want seeded sub_9 from inner-lock hit", subs, err)
	}
	if lister.calls != 0 {
		t.Fatalf("lister calls = %d, want 0 on inner-lock hit", lister.calls)
	}
}

func TestFetchErrorPropagates(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	boom := errors.New("store down")
	cached := newCached(newFakeStore(), &fakeLister{err: boom})

	if _, err := cached.ListPaymentSubscriptionsForUser(ctx, userID); !errors.Is(err, boom) {
		t.Fatalf("list error = %v, want wrapped boom", err)
	}
}

func TestNilSubscriptionsCachedAsEmpty(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	lister := &fakeLister{subs: nil}
	cached := newCached(newFakeStore(), lister)

	subs, err := cached.ListPaymentSubscriptionsForUser(ctx, userID)
	if err != nil || len(subs) != 0 {
		t.Fatalf("list = (%v, %v), want empty", subs, err)
	}
	if _, err := cached.ListPaymentSubscriptionsForUser(ctx, userID); err != nil {
		t.Fatalf("second list: %v", err)
	}
	if lister.calls != 1 {
		t.Fatalf("lister calls = %d, want 1 (empty result cached)", lister.calls)
	}
}

func TestStoreGetErrorFallsBackToFetch(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	store := newFakeStore()
	store.getErr = errors.New("cache down")
	lister := &fakeLister{subs: []paymentmodels.PaymentSubscription{seedSub("sub_1")}}
	cached := newCached(store, lister)

	subs, err := cached.ListPaymentSubscriptionsForUser(ctx, userID)
	if err != nil || len(subs) != 1 {
		t.Fatalf("list = (%v, %v), want fetched subs despite cache read failure", subs, err)
	}
}

func TestVersionMismatchRefetches(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	store := newFakeStore()
	store.values[dataKey(userID)] = []byte(`{"v":0,"subscriptions":[{"Environment":"production","SubscriptionID":"sub_old","Status":"active"}]}`)
	lister := &fakeLister{subs: []paymentmodels.PaymentSubscription{seedSub("sub_1")}}
	cached := newCached(store, lister)

	subs, err := cached.ListPaymentSubscriptionsForUser(ctx, userID)
	if err != nil || len(subs) != 1 || subs[0].SubscriptionID != "sub_1" {
		t.Fatalf("list = (%v, %v), want refetched sub_1", subs, err)
	}
	if lister.calls != 1 {
		t.Fatalf("lister calls = %d, want 1", lister.calls)
	}
}

func TestPutErrorStillReturnsSubscriptions(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	store := newFakeStore()
	store.setErr = errors.New("cache down")
	lister := &fakeLister{subs: []paymentmodels.PaymentSubscription{seedSub("sub_1")}}
	cached := newCached(store, lister)

	subs, err := cached.ListPaymentSubscriptionsForUser(ctx, userID)
	if err != nil || len(subs) != 1 {
		t.Fatalf("list = (%v, %v), want subs despite put failure", subs, err)
	}
}

func TestInvalidateDeletesAndToleratesDeleteError(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	store := newFakeStore()
	lister := &fakeLister{subs: []paymentmodels.PaymentSubscription{seedSub("sub_1")}}
	cached := newCached(store, lister)

	if _, err := cached.ListPaymentSubscriptionsForUser(ctx, userID); err != nil {
		t.Fatalf("prime list: %v", err)
	}
	if err := cached.Invalidate(ctx, userID); err != nil {
		t.Fatalf("Invalidate: %v", err)
	}
	if store.has(dataKey(userID)) {
		t.Fatal("cache key still present after Invalidate")
	}
	if _, err := cached.ListPaymentSubscriptionsForUser(ctx, userID); err != nil {
		t.Fatalf("list after invalidate: %v", err)
	}
	if lister.calls != 2 {
		t.Fatalf("lister calls = %d, want 2 after invalidation", lister.calls)
	}

	store.deleteErr = errors.New("cache down")
	if err := cached.Invalidate(ctx, userID); err != nil {
		t.Fatalf("Invalidate with failing delete = %v, want nil (best-effort)", err)
	}
}
