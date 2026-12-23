package sessions_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	sessionsmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/sessions"
	sessionsrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/sessions"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
	sessionsvc "github.com/kunalPisolkar24/detectAI/services/users/internal/services/sessions"
)

var errUnused = errors.New("unused fake call")

type fakeSessions struct {
	revokeErr     error
	revokeAllErr  error
	listErr       error
	cleanupErr    error
	summaries     []sessionsmodels.SessionSummary
	cleanupCount  int
	revokedID     uuid.UUID
	revokedUserID uuid.UUID
	revokedAllFor uuid.UUID
	cleanupLimit  int
}

func (f *fakeSessions) CreateSession(context.Context, sessionsmodels.Session) error {
	return errUnused
}

func (f *fakeSessions) GetSessionByID(context.Context, uuid.UUID) (sessionsmodels.SessionLookup, error) {
	return sessionsmodels.SessionLookup{}, errUnused
}

func (f *fakeSessions) TouchSession(context.Context, sessionsrepo.TouchSessionInput) (bool, error) {
	return false, errUnused
}

func (f *fakeSessions) ListSessionsForUser(context.Context, uuid.UUID, uuid.UUID) ([]sessionsmodels.SessionSummary, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.summaries, nil
}

func (f *fakeSessions) RevokeSession(_ context.Context, id, userID uuid.UUID) error {
	f.revokedID = id
	f.revokedUserID = userID
	return f.revokeErr
}

func (f *fakeSessions) RevokeAllSessionsForUser(_ context.Context, userID uuid.UUID) error {
	f.revokedAllFor = userID
	return f.revokeAllErr
}

func (f *fakeSessions) CleanupExpiredSessions(_ context.Context, limit int) (int, error) {
	f.cleanupLimit = limit
	if f.cleanupErr != nil {
		return 0, f.cleanupErr
	}
	return f.cleanupCount, nil
}

type fakeInvalidator struct {
	err   error
	calls []uuid.UUID
}

func (f *fakeInvalidator) Invalidate(_ context.Context, id uuid.UUID) error {
	f.calls = append(f.calls, id)
	return f.err
}

func newService(sessions *fakeSessions, invalidator *fakeInvalidator) sessionsvc.SessionService {
	return sessionsvc.NewSessionService(sessionsvc.SessionDependencies{
		Sessions: sessions,
		Cache:    invalidator,
	})
}

func TestLogoutRevokesAndInvalidates(t *testing.T) {
	sessions := &fakeSessions{}
	invalidator := &fakeInvalidator{}
	svc := newService(sessions, invalidator)
	userID, sessionID := uuid.New(), uuid.New()

	if err := svc.Logout(context.Background(), userID, sessionID); err != nil {
		t.Fatalf("Logout: %v", err)
	}
	if sessions.revokedID != sessionID || sessions.revokedUserID != userID {
		t.Fatalf("RevokeSession = (%v, %v), want (session %v, user %v)", sessions.revokedID, sessions.revokedUserID, sessionID, userID)
	}
	if len(invalidator.calls) != 1 || invalidator.calls[0] != userID {
		t.Fatalf("invalidations = %v, want [%v]", invalidator.calls, userID)
	}
}

func TestRevokeSessionRevokesAndInvalidates(t *testing.T) {
	sessions := &fakeSessions{}
	invalidator := &fakeInvalidator{}
	svc := newService(sessions, invalidator)
	userID, sessionID := uuid.New(), uuid.New()

	if err := svc.RevokeSession(context.Background(), userID, sessionID); err != nil {
		t.Fatalf("RevokeSession: %v", err)
	}
	if sessions.revokedID != sessionID || sessions.revokedUserID != userID {
		t.Fatalf("RevokeSession = (%v, %v), want (session %v, user %v)", sessions.revokedID, sessions.revokedUserID, sessionID, userID)
	}
	if len(invalidator.calls) != 1 || invalidator.calls[0] != userID {
		t.Fatalf("invalidations = %v, want [%v]", invalidator.calls, userID)
	}
}

func TestLogoutRevokeFailureSkipsInvalidation(t *testing.T) {
	boom := errors.New("store down")
	sessions := &fakeSessions{revokeErr: boom}
	invalidator := &fakeInvalidator{}
	svc := newService(sessions, invalidator)

	err := svc.Logout(context.Background(), uuid.New(), uuid.New())
	if !errors.Is(err, boom) {
		t.Fatalf("Logout error = %v, want %v", err, boom)
	}
	if len(invalidator.calls) != 0 {
		t.Fatalf("invalidations = %v, want none after revoke failure", invalidator.calls)
	}
}

func TestLogoutInvalidatorFailureIsSwallowed(t *testing.T) {
	sessions := &fakeSessions{}
	invalidator := &fakeInvalidator{err: errors.New("cache down")}
	svc := newService(sessions, invalidator)
	userID := uuid.New()

	if err := svc.Logout(context.Background(), userID, uuid.New()); err != nil {
		t.Fatalf("Logout = %v, want nil despite failing invalidator", err)
	}
	if len(invalidator.calls) != 1 || invalidator.calls[0] != userID {
		t.Fatalf("invalidations = %v, want [%v] attempted", invalidator.calls, userID)
	}
}

func TestLogoutAllRevokesAllAndInvalidates(t *testing.T) {
	sessions := &fakeSessions{}
	invalidator := &fakeInvalidator{}
	svc := newService(sessions, invalidator)
	userID := uuid.New()

	if err := svc.LogoutAll(context.Background(), userID); err != nil {
		t.Fatalf("LogoutAll: %v", err)
	}
	if sessions.revokedAllFor != userID {
		t.Fatalf("RevokeAllSessionsForUser = %v, want %v", sessions.revokedAllFor, userID)
	}
	if len(invalidator.calls) != 1 || invalidator.calls[0] != userID {
		t.Fatalf("invalidations = %v, want [%v]", invalidator.calls, userID)
	}
}

func TestLogoutAllFailureSkipsInvalidation(t *testing.T) {
	boom := errors.New("store down")
	sessions := &fakeSessions{revokeAllErr: boom}
	invalidator := &fakeInvalidator{}
	svc := newService(sessions, invalidator)

	err := svc.LogoutAll(context.Background(), uuid.New())
	if !errors.Is(err, boom) {
		t.Fatalf("LogoutAll error = %v, want %v", err, boom)
	}
	if len(invalidator.calls) != 0 {
		t.Fatalf("invalidations = %v, want none after revoke-all failure", invalidator.calls)
	}
}

func TestListSessionsPassthrough(t *testing.T) {
	want := []sessionsmodels.SessionSummary{{ID: uuid.New()}, {ID: uuid.New()}}
	sessions := &fakeSessions{summaries: want}
	svc := newService(sessions, &fakeInvalidator{})

	got, err := svc.ListSessions(context.Background(), uuid.New(), uuid.New())
	if err != nil {
		t.Fatalf("ListSessions: %v", err)
	}
	if len(got) != len(want) || got[0].ID != want[0].ID || got[1].ID != want[1].ID {
		t.Fatalf("ListSessions = %+v, want %+v", got, want)
	}
}

func TestListSessionsPropagatesError(t *testing.T) {
	boom := errors.New("store down")
	svc := newService(&fakeSessions{listErr: boom}, &fakeInvalidator{})

	if _, err := svc.ListSessions(context.Background(), uuid.New(), uuid.New()); !errors.Is(err, boom) {
		t.Fatalf("ListSessions error = %v, want %v", err, boom)
	}
}

func TestCleanupValidatesBatchLimit(t *testing.T) {
	for _, limit := range []int{0, -1, 10001} {
		sessions := &fakeSessions{}
		svc := newService(sessions, &fakeInvalidator{})

		if _, err := svc.Cleanup(context.Background(), limit); !errors.Is(err, services.ErrInvalidInput) {
			t.Fatalf("Cleanup(%d) error = %v, want ErrInvalidInput", limit, err)
		}
		if sessions.cleanupLimit != 0 {
			t.Fatalf("Cleanup(%d) reached the repository with limit %d", limit, sessions.cleanupLimit)
		}
	}
}

func TestCleanupPassthroughAndError(t *testing.T) {
	sessions := &fakeSessions{cleanupCount: 7}
	svc := newService(sessions, &fakeInvalidator{})

	deleted, err := svc.Cleanup(context.Background(), 10)
	if err != nil {
		t.Fatalf("Cleanup: %v", err)
	}
	if deleted != 7 || sessions.cleanupLimit != 10 {
		t.Fatalf("Cleanup = (%d, repo limit %d), want (7, 10)", deleted, sessions.cleanupLimit)
	}

	boom := errors.New("store down")
	svc = newService(&fakeSessions{cleanupErr: boom}, &fakeInvalidator{})
	if _, err := svc.Cleanup(context.Background(), 10); !errors.Is(err, boom) {
		t.Fatalf("Cleanup error = %v, want %v", err, boom)
	}
}
