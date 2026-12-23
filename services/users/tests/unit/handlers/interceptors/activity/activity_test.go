package activity_test

import (
	"context"
	"encoding/json"
	"errors"
	"go.uber.org/zap"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/interceptors/activity"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/interceptors/auth"
	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	authrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/auth"
	userv1 "github.com/kunalPisolkar24/detectAI/services/users/proto/users/user"
	userconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/user/usersv1connect"
)

var (
	testUserID    = uuid.MustParse("11111111-1111-1111-1111-111111111111")
	testSessionID = uuid.MustParse("22222222-2222-2222-2222-222222222222")
)

const testAPIKey = "test-api-key-0123456789"

type fakeSessions struct{}

func (fakeSessions) GetSessionByID(context.Context, uuid.UUID) (authmodels.SessionLookup, error) {
	return authmodels.SessionLookup{Session: authmodels.Session{
		ID: testSessionID, UserID: testUserID, ExpiresAt: time.Now().Add(time.Hour),
	}}, nil
}

type fakeToucher struct {
	calls     int
	seenAt    time.Time
	expiresAt time.Time
	maxAge    time.Duration
}

func (f *fakeToucher) TouchSession(_ context.Context, in authrepo.TouchSessionInput) (bool, error) {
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

type stubUserHandler struct{}

var stubErr = connect.NewError(connect.CodeUnimplemented, errors.New("unused"))

func (stubUserHandler) GetMe(context.Context, *connect.Request[userv1.GetMeRequest]) (*connect.Response[userv1.User], error) {
	return connect.NewResponse(&userv1.User{Id: testUserID.String(), Email: "ada@example.com"}), nil
}

func (stubUserHandler) GetUsage(context.Context, *connect.Request[userv1.GetUsageRequest]) (*connect.Response[userv1.Usage], error) {
	return nil, stubErr
}

func (stubUserHandler) Logout(context.Context, *connect.Request[userv1.LogoutRequest]) (*connect.Response[emptypb.Empty], error) {
	return nil, stubErr
}

func (stubUserHandler) LogoutAll(context.Context, *connect.Request[userv1.LogoutAllRequest]) (*connect.Response[emptypb.Empty], error) {
	return nil, stubErr
}

func (stubUserHandler) ListSessions(context.Context, *connect.Request[userv1.ListSessionsRequest]) (*connect.Response[userv1.ListSessionsResponse], error) {
	return nil, stubErr
}

func (stubUserHandler) RevokeSession(context.Context, *connect.Request[userv1.RevokeSessionRequest]) (*connect.Response[emptypb.Empty], error) {
	return nil, stubErr
}

func (stubUserHandler) Cleanup(context.Context, *connect.Request[userv1.CleanupRequest]) (*connect.Response[userv1.CleanupResponse], error) {
	return nil, stubErr
}

func (stubUserHandler) UpdateProfile(context.Context, *connect.Request[userv1.UpdateProfileRequest]) (*connect.Response[userv1.User], error) {
	return nil, stubErr
}

func (stubUserHandler) ListLinkedAccounts(context.Context, *connect.Request[userv1.ListLinkedAccountsRequest]) (*connect.Response[userv1.ListLinkedAccountsResponse], error) {
	return nil, stubErr
}

func (stubUserHandler) LinkOAuthAccount(context.Context, *connect.Request[userv1.LinkOAuthAccountRequest]) (*connect.Response[userv1.ListLinkedAccountsResponse], error) {
	return nil, stubErr
}

func newServer(t *testing.T, toucher *fakeToucher, cacheStore *fakeStore) userconnect.UserServiceClient {
	t.Helper()
	interceptors := connect.WithInterceptors(
		auth.NewAPIKeyInterceptor(testAPIKey, observability.NullTelemetry{}),
		auth.NewUserAuthInterceptor(fakeSessions{}, observability.NullTelemetry{}),
		activity.NewSessionActivityInterceptor(activity.Dependencies{Touch: toucher, Cache: cacheStore, Logger: zap.NewNop(), SessionTTL: testSessionTTL, SessionMaxLifetime: testSessionMaxLifetime}),
	)
	path, handler := userconnect.NewUserServiceHandler(stubUserHandler{}, interceptors)
	mux := http.NewServeMux()
	mux.Handle(path, handler)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return userconnect.NewUserServiceClient(server.Client(), server.URL)
}

func getMeRequest() *connect.Request[userv1.GetMeRequest] {
	req := connect.NewRequest(&userv1.GetMeRequest{})
	req.Header().Set("x-api-key", testAPIKey)
	req.Header().Set("X-Session-Id", testSessionID.String())
	return req
}

func TestActivityTouchesOncePerWindow(t *testing.T) {
	toucher := &fakeToucher{}
	client := newServer(t, toucher, newFakeStore())
	ctx := context.Background()

	for i := 0; i < 2; i++ {
		if _, err := client.GetMe(ctx, getMeRequest()); err != nil {
			t.Fatalf("GetMe %d: %v", i, err)
		}
	}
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
	client := newServer(t, toucher, store)

	if _, err := client.GetMe(context.Background(), getMeRequest()); err != nil {
		t.Fatalf("GetMe: %v", err)
	}
	if toucher.calls != 1 {
		t.Fatalf("touch calls = %d, want 1 despite cache read error", toucher.calls)
	}
}

type errToucher struct{}

func (errToucher) TouchSession(context.Context, authrepo.TouchSessionInput) (bool, error) {
	return false, errors.New("touch failed")
}

func TestActivityTouchErrorStillServes(t *testing.T) {
	toucher := &errToucher{}
	interceptors := connect.WithInterceptors(
		auth.NewAPIKeyInterceptor(testAPIKey, observability.NullTelemetry{}),
		auth.NewUserAuthInterceptor(fakeSessions{}, observability.NullTelemetry{}),
		activity.NewSessionActivityInterceptor(activity.Dependencies{Touch: toucher, Cache: newFakeStore(), Logger: zap.NewNop(), SessionTTL: testSessionTTL, SessionMaxLifetime: testSessionMaxLifetime}),
	)
	path, handler := userconnect.NewUserServiceHandler(stubUserHandler{}, interceptors)
	mux := http.NewServeMux()
	mux.Handle(path, handler)
	server := httptest.NewServer(mux)
	defer server.Close()

	c := userconnect.NewUserServiceClient(server.Client(), server.URL)
	if _, err := c.GetMe(context.Background(), getMeRequest()); err != nil {
		t.Fatalf("GetMe with failing toucher: %v", err)
	}
}

func TestActivityMarkerWriteFailureStillTouches(t *testing.T) {
	toucher := &fakeToucher{}
	store := newFakeStore()
	store.setErr = errors.New("redis write down")
	interceptors := connect.WithInterceptors(
		auth.NewAPIKeyInterceptor(testAPIKey, observability.NullTelemetry{}),
		auth.NewUserAuthInterceptor(fakeSessions{}, observability.NullTelemetry{}),
		activity.NewSessionActivityInterceptor(activity.Dependencies{Touch: toucher, Cache: store, Logger: zap.NewNop(), SessionTTL: testSessionTTL, SessionMaxLifetime: testSessionMaxLifetime}),
	)
	path, handler := userconnect.NewUserServiceHandler(stubUserHandler{}, interceptors)
	mux := http.NewServeMux()
	mux.Handle(path, handler)
	server := httptest.NewServer(mux)
	defer server.Close()

	c := userconnect.NewUserServiceClient(server.Client(), server.URL)
	if _, err := c.GetMe(context.Background(), getMeRequest()); err != nil {
		t.Fatalf("GetMe with failing marker write: %v", err)
	}
	if toucher.calls != 1 {
		t.Fatalf("touch calls = %d, want 1 despite marker write failure", toucher.calls)
	}
}
