package sessions_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	sessionsrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/sessions"
	"github.com/kunalPisolkar24/detectAI/services/users/tests/integration/support"
)

func TestMain(m *testing.M) {
	support.Main(m)
}

func TestSessionLifecycle(t *testing.T) {
	repo := support.NewRepo(t)
	ctx := context.Background()
	user := support.TestUser("sam@example.com")
	session := support.TestSession(user.ID, time.Now().Add(time.Hour))
	if err := repo.RegisterUser(ctx, user, session, uuid.New()); err != nil {
		t.Fatalf("RegisterUser: %v", err)
	}

	lookup, err := repo.GetSessionByID(ctx, session.ID)
	if err != nil || lookup.Session.UserID != user.ID {
		t.Fatalf("GetSessionByID = (%+v, %v)", lookup, err)
	}
	if _, err := repo.GetSessionByID(ctx, uuid.New()); !errors.Is(err, models.ErrInvalidToken) {
		t.Fatalf("missing session error = %v, want ErrInvalidToken", err)
	}

	now := time.Now()
	touched, err := repo.TouchSession(ctx, sessionsrepo.TouchSessionInput{ID: session.ID, SeenAt: now, ExpiresAt: now.Add(7 * 24 * time.Hour), MaxAge: 14 * 24 * time.Hour})
	if err != nil || !touched {
		t.Fatalf("TouchSession = (%v, %v), want true", touched, err)
	}
	slid, err := repo.GetSessionByID(ctx, session.ID)
	if err != nil {
		t.Fatalf("GetSessionByID after slide: %v", err)
	}
	if delta := slid.Session.ExpiresAt.Sub(slid.Session.CreatedAt); delta < 7*24*time.Hour-time.Minute || delta > 7*24*time.Hour+time.Minute {
		t.Fatalf("slid expiry-created = %v, want ~7d", delta)
	}

	// A touch asking for +30d with a 1h max age clamps to created_at + 1h.
	now = time.Now()
	touched, err = repo.TouchSession(ctx, sessionsrepo.TouchSessionInput{ID: session.ID, SeenAt: now, ExpiresAt: now.Add(30 * 24 * time.Hour), MaxAge: time.Hour})
	if err != nil || !touched {
		t.Fatalf("TouchSession clamp = (%v, %v), want true", touched, err)
	}
	clamped, err := repo.GetSessionByID(ctx, session.ID)
	if err != nil {
		t.Fatalf("GetSessionByID after clamp: %v", err)
	}
	if delta := clamped.Session.ExpiresAt.Sub(clamped.Session.CreatedAt); delta < time.Hour-time.Minute || delta > time.Hour+time.Minute {
		t.Fatalf("clamped expiry-created = %v, want ~1h", delta)
	}

	second := support.TestSession(user.ID, time.Now().Add(time.Hour))
	if err := repo.CreateSession(ctx, second); err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	sessions, err := repo.ListSessionsForUser(ctx, user.ID, second.ID)
	if err != nil || len(sessions) != 2 {
		t.Fatalf("ListSessionsForUser = (%d sessions, %v), want 2", len(sessions), err)
	}
	if sessions[0].ID != second.ID {
		t.Fatalf("ListSessionsForUser first = %v, want current session %v first despite older activity", sessions[0].ID, second.ID)
	}

	if err := repo.RevokeSession(ctx, second.ID, user.ID); err != nil {
		t.Fatalf("RevokeSession: %v", err)
	}
	revoked, err := repo.GetSessionByID(ctx, second.ID)
	if err != nil || !revoked.Session.RevokedAt.Valid {
		t.Fatalf("revoked session = (%+v, %v)", revoked.Session, err)
	}

	if err := repo.RevokeAllSessionsForUser(ctx, user.ID); err != nil {
		t.Fatalf("RevokeAllSessionsForUser: %v", err)
	}
	afterAll, err := repo.GetSessionByID(ctx, session.ID)
	if err != nil || !afterAll.Session.RevokedAt.Valid {
		t.Fatalf("session after revoke-all = (%+v, %v)", afterAll.Session, err)
	}
}
