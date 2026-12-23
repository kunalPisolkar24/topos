package activity_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/activity"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/auth"
	sessionsmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/sessions"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	sessionsrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/sessions"
)

var (
	testUserID    = uuid.MustParse("11111111-1111-1111-1111-111111111111")
	testSessionID = uuid.MustParse("22222222-2222-2222-2222-222222222222")
)

type fakeSessions struct{}

func (fakeSessions) GetSessionByID(context.Context, uuid.UUID) (sessionsmodels.SessionLookup, error) {
	return sessionsmodels.SessionLookup{Session: sessionsmodels.Session{
		ID: testSessionID, UserID: testUserID, ExpiresAt: time.Now().Add(time.Hour),
	}}, nil
}

func authedContext(t *testing.T) context.Context {
	t.Helper()
	header := http.Header{}
	header.Set("X-Session-Id", testSessionID.String())
	ctx, err := auth.Authenticate(context.Background(), header, fakeSessions{}, observability.NullTelemetry{})
	if err != nil {
		t.Fatalf("Authenticate: %v", err)
	}
	return ctx
}

type fakeToucher struct {
	calls     int
	seenAt    time.Time
	expiresAt time.Time
	maxAge    time.Duration
}

func (f *fakeToucher) TouchSession(_ context.Context, in sessionsrepo.TouchSessionInput) (bool, error) {
	seenAt, expiresAt, maxAge := in.SeenAt, in.ExpiresAt, in.MaxAge
	f.calls++
	f.seenAt = seenAt
	f.expiresAt = expiresAt
	f.maxAge = maxAge
	return true, nil
}

const (
	testSessionTTL         = time.Hour
	testSessionMaxLifetime = 2 * time.Hour
)

type fakeStore struct {
	mu     sync.Mutex
	values map[string][]byte
	getErr error
	setErr error
}

func newFakeStore() *fakeStore { return &fakeStore{values: map[string][]byte{}} }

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

func (f *fakeStore) Delete(_ context.Context, keys ...string) error { return nil }

func newToucher(touch activity.SessionToucher, cache *fakeStore) *activity.Toucher {
	return activity.New(activity.Dependencies{
		Touch: touch, Cache: cache, Logger: zap.NewNop(),
		SessionTTL: testSessionTTL, SessionMaxLifetime: testSessionMaxLifetime,
	})
}

func TestActivityTouchesOncePerWindow(t *testing.T) {
	toucher := &fakeToucher{}
	touch := newToucher(toucher, newFakeStore())
	ctx := authedContext(t)

	touch.Touch(ctx)
	touch.Touch(ctx)

	if toucher.calls != 1 {
		t.Fatalf("touch calls = %d, want 1 (second call served by touch marker)", toucher.calls)
	}
	if want := toucher.seenAt.Add(testSessionTTL); !toucher.expiresAt.Equal(want) {
		t.Fatalf("touch expiresAt = %v, want seenAt+TTL %v", toucher.expiresAt, want)
	}
	if toucher.maxAge != testSessionMaxLifetime {
		t.Fatalf("touch maxAge = %v, want %v", toucher.maxAge, testSessionMaxLifetime)
	}
}

func TestActivityTouchesDespiteCacheError(t *testing.T) {
	toucher := &fakeToucher{}
	store := newFakeStore()
	store.getErr = errors.New("redis down")

	newToucher(toucher, store).Touch(authedContext(t))

	if toucher.calls != 1 {
		t.Fatalf("touch calls = %d, want 1 despite cache read error", toucher.calls)
	}
}

type errToucher struct{}

func (errToucher) TouchSession(context.Context, sessionsrepo.TouchSessionInput) (bool, error) {
	return false, errors.New("touch failed")
}

func TestActivityTouchErrorStillServes(t *testing.T) {
	// Touch swallows the failure (warns and returns); reaching the
	// assertion at all is the "still serves" contract.
	newToucher(errToucher{}, newFakeStore()).Touch(authedContext(t))
}

func TestActivityMarkerWriteFailureStillTouches(t *testing.T) {
	toucher := &fakeToucher{}
	store := newFakeStore()
	store.setErr = errors.New("redis write down")

	newToucher(toucher, store).Touch(authedContext(t))

	if toucher.calls != 1 {
		t.Fatalf("touch calls = %d, want 1 despite marker write failure", toucher.calls)
	}
}

func TestActivitySkipsUnauthenticatedContext(t *testing.T) {
	toucher := &fakeToucher{}
	newToucher(toucher, newFakeStore()).Touch(context.Background())
	if toucher.calls != 0 {
		t.Fatalf("touch calls = %d, want 0 without an authenticated session", toucher.calls)
	}
}
