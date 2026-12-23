package geo_test

import (
	"context"
	"encoding/json"
	"errors"
	"go.uber.org/zap"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"sync"
	"testing"
	"time"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/store"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/geo"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
)

func TestPublicTable(t *testing.T) {
	cases := []struct {
		ip   string
		want bool
	}{
		{"8.8.8.8", true},
		{"1.1.1.1", true},
		{"192.168.1.1", false},
		{"10.0.0.5", false},
		{"127.0.0.1", false},
		{"169.254.1.1", false},
		{"0.0.0.0", false},
	}
	for _, tc := range cases {
		if got := geo.Public(netip.MustParseAddr(tc.ip)); got != tc.want {
			t.Errorf("Public(%s) = %v, want %v", tc.ip, got, tc.want)
		}
	}
	if geo.Public(netip.Addr{}) {
		t.Error("Public(invalid) = true, want false")
	}
}

func TestNullLocator(t *testing.T) {
	loc, err := geo.Null{}.Locate(context.Background(), netip.MustParseAddr("8.8.8.8"))
	if err != nil || loc != (geo.Location{}) {
		t.Fatalf("Null.Locate = (%+v, %v), want empty without error", loc, err)
	}
}

type fakeStore struct {
	mu     sync.Mutex
	values map[string][]byte
	getErr error
	setErr error
}

var _ store.Store = (*fakeStore)(nil)

func newFakeStore() *fakeStore {
	return &fakeStore{values: map[string][]byte{}}
}

func (f *fakeStore) Get(_ context.Context, key string, into any) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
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

func (f *fakeStore) Delete(_ context.Context, keys ...string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, key := range keys {
		delete(f.values, key)
	}
	return nil
}

type fakeLocator struct {
	loc   geo.Location
	err   error
	calls int
}

func (f *fakeLocator) Locate(context.Context, netip.Addr) (geo.Location, error) {
	f.calls++
	return f.loc, f.err
}

func TestCachedLocator(t *testing.T) {
	ctx := context.Background()
	ip := netip.MustParseAddr("8.8.4.4")
	underlying := &fakeLocator{loc: geo.Location{CountryCode: "US", City: "NYC"}}
	cached := geo.NewCached(underlying, newFakeStore(), time.Minute, observability.NullTelemetry{}, zap.NewNop())

	first, err := cached.Locate(ctx, ip)
	if err != nil || first.CountryCode != "US" {
		t.Fatalf("first Locate = (%+v, %v)", first, err)
	}
	second, err := cached.Locate(ctx, ip)
	if err != nil || second.City != "NYC" {
		t.Fatalf("second Locate = (%+v, %v)", second, err)
	}
	if underlying.calls != 1 {
		t.Fatalf("underlying calls = %d, want 1 (second served from cache)", underlying.calls)
	}

	// Private IPs never reach the locator or the cache.
	loc, err := cached.Locate(ctx, netip.MustParseAddr("10.0.0.1"))
	if err != nil || loc != (geo.Location{}) || underlying.calls != 1 {
		t.Fatalf("private Locate = (%+v, %v), calls=%d", loc, err, underlying.calls)
	}
}

func TestCachedLocatorErrors(t *testing.T) {
	ctx := context.Background()
	ip := netip.MustParseAddr("8.8.4.4")

	// Locator failure propagates.
	failing := &fakeLocator{err: errors.New("api down")}
	cached := geo.NewCached(failing, newFakeStore(), time.Minute, nil, zap.NewNop())
	if _, err := cached.Locate(ctx, ip); err == nil {
		t.Fatal("Locate with failing locator succeeded, want error")
	}

	// Store failures degrade: get error falls through to locator, set error swallowed.
	brokenStore := newFakeStore()
	brokenStore.getErr = errors.New("redis down")
	brokenStore.setErr = errors.New("redis down")
	underlying := &fakeLocator{loc: geo.Location{CountryCode: "DE"}}
	cached = geo.NewCached(underlying, brokenStore, time.Minute, nil, zap.NewNop())
	loc, err := cached.Locate(ctx, ip)
	if err != nil || loc.CountryCode != "DE" {
		t.Fatalf("Locate with broken store = (%+v, %v), want locator result", loc, err)
	}
}

func TestNewIPGeolocationConstructs(t *testing.T) {
	client, err := geo.NewIPGeolocation("test-key", observability.NullTelemetry{})
	if err != nil {
		t.Fatalf("NewIPGeolocation: %v", err)
	}
	client.Close()
}

func TestIPGeolocationLocate(t *testing.T) {
	var hits int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"location":{"country_code2":"US","city":"NYC"}}`))
	}))
	defer server.Close()

	client, err := geo.NewIPGeolocationWithBaseURL("test-key", server.URL, observability.NullTelemetry{})
	if err != nil {
		t.Fatalf("NewIPGeolocationWithBaseURL: %v", err)
	}
	defer client.Close()

	loc, err := client.Locate(context.Background(), netip.MustParseAddr("8.8.8.8"))
	if err != nil {
		t.Fatalf("Locate: %v", err)
	}
	if loc.CountryCode != "US" || loc.City != "NYC" {
		t.Fatalf("Locate = %+v, want US/NYC", loc)
	}
	if hits != 1 {
		t.Fatalf("server hits = %d, want 1", hits)
	}

	// Private IPs short-circuit without calling the API.
	if _, err := client.Locate(context.Background(), netip.MustParseAddr("192.168.0.1")); err != nil {
		t.Fatalf("Locate private: %v", err)
	}
	if hits != 1 {
		t.Fatalf("server hits after private = %d, want still 1", hits)
	}
}

func TestIPGeolocationUpstreamError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"status":false}`))
	}))
	defer server.Close()

	client, err := geo.NewIPGeolocationWithBaseURL("test-key", server.URL, observability.NullTelemetry{})
	if err != nil {
		t.Fatalf("NewIPGeolocationWithBaseURL: %v", err)
	}
	defer client.Close()

	if _, err := client.Locate(context.Background(), netip.MustParseAddr("8.8.8.8")); err == nil {
		t.Fatal("Locate against 500 upstream succeeded, want error")
	}
}

func TestNewIPGeolocationBadBaseURL(t *testing.T) {
	client, err := geo.NewIPGeolocationWithBaseURL("test-key", "://bad-url", observability.NullTelemetry{})
	if err == nil {
		client.Close()
		t.Fatal("NewIPGeolocationWithBaseURL with bad URL succeeded, want error")
	}
}
