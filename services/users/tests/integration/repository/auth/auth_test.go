package auth_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/db/sqlc"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/repository"
	authrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/tests/integration/support"
)

func TestMain(m *testing.M) {
	support.Main(m)
}

func newRepo(t *testing.T) *repository.Postgres {
	t.Helper()
	fixture := support.Postgres(t)
	support.ResetPostgres(t, fixture.Pool)
	return repository.New(sqlc.New(fixture.Pool), fixture.Pool)
}

func testUser(email string) authmodels.User {
	username, _, _ := strings.Cut(email, "@")
	return authmodels.User{
		ID:           uuid.New(),
		Email:        email,
		Username:     username,
		FirstName:    sql.NullString{String: "Test", Valid: true},
		PasswordHash: sql.NullString{String: "hash", Valid: true},
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
}

func testSession(userID uuid.UUID, expiresAt time.Time) authmodels.Session {
	return authmodels.Session{
		ID:         uuid.New(),
		UserID:     userID,
		ExpiresAt:  expiresAt,
		CreatedAt:  time.Now(),
		DeviceType: "desktop",
	}
}

func TestRegisterAndLookupUser(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()
	user := testUser("ada@example.com")
	session := testSession(user.ID, time.Now().Add(time.Hour))
	identityID := uuid.New()

	if err := repo.RegisterUser(ctx, user, session, identityID); err != nil {
		t.Fatalf("RegisterUser: %v", err)
	}

	byID, err := repo.GetUserByID(ctx, user.ID)
	if err != nil || byID.Email != "ada@example.com" {
		t.Fatalf("GetUserByID = (%+v, %v)", byID, err)
	}
	byEmail, err := repo.GetUserByEmail(ctx, "ada@example.com")
	if err != nil || byEmail.ID != user.ID || byEmail.Username != "ada" {
		t.Fatalf("GetUserByEmail = (%+v, %v)", byEmail, err)
	}
	byUsername, err := repo.GetUserByUsername(ctx, "ada")
	if err != nil || byUsername.ID != user.ID {
		t.Fatalf("GetUserByUsername = (%+v, %v)", byUsername, err)
	}
	creds, err := repo.GetCredentialsByEmail(ctx, "ada@example.com")
	if err != nil || creds.UserID != user.ID || creds.PasswordHash != "hash" {
		t.Fatalf("GetCredentialsByEmail = (%+v, %v)", creds, err)
	}
	if _, err := repo.GetUserByID(ctx, uuid.New()); !errors.Is(err, models.ErrNotFound) {
		t.Fatalf("missing user error = %v, want ErrNotFound", err)
	}
}

func TestRegisterOAuthUserAndIdentities(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()
	user := testUser("grace@example.com")
	session := testSession(user.ID, time.Now().Add(time.Hour))

	verifiedAt := time.Now()
	err := repo.RegisterOAuthUser(ctx, authrepo.RegisterOAuthUserInput{User: user, Session: session, IdentityID: uuid.New(), EmailVerifiedAt: verifiedAt, Provider: authmodels.ProviderGoogle, ProviderAccountID: "google-123"})
	if err != nil {
		t.Fatalf("RegisterOAuthUser: %v", err)
	}

	identity, err := repo.GetAuthIdentity(ctx, authmodels.ProviderGoogle, "google-123")
	if err != nil || identity.UserID != user.ID {
		t.Fatalf("GetAuthIdentity = (%+v, %v)", identity, err)
	}
	identities, err := repo.ListAuthIdentitiesForUser(ctx, user.ID)
	if err != nil || len(identities) != 1 {
		t.Fatalf("ListAuthIdentitiesForUser = (%+v, %v)", identities, err)
	}
}

func TestSessionLifecycle(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()
	user := testUser("sam@example.com")
	session := testSession(user.ID, time.Now().Add(time.Hour))
	if err := repo.RegisterUser(ctx, user, session, uuid.New()); err != nil {
		t.Fatalf("RegisterUser: %v", err)
	}

	lookup, err := repo.GetSessionByID(ctx, session.ID)
	if err != nil || lookup.Session.UserID != user.ID {
		t.Fatalf("GetSessionByID = (%+v, %v)", lookup, err)
	}

	now := time.Now()
	touched, err := repo.TouchSession(ctx, authrepo.TouchSessionInput{ID: session.ID, SeenAt: now, ExpiresAt: now.Add(7 * 24 * time.Hour), MaxAge: 14 * 24 * time.Hour})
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
	touched, err = repo.TouchSession(ctx, authrepo.TouchSessionInput{ID: session.ID, SeenAt: now, ExpiresAt: now.Add(30 * 24 * time.Hour), MaxAge: time.Hour})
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

	second := testSession(user.ID, time.Now().Add(time.Hour))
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

func TestProfileVerificationAndCleanup(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()
	user := testUser("pat@example.com")
	live := testSession(user.ID, time.Now().Add(time.Hour))
	if err := repo.RegisterUser(ctx, user, live, uuid.New()); err != nil {
		t.Fatalf("RegisterUser: %v", err)
	}
	expired := testSession(user.ID, time.Now().Add(-time.Hour))
	if err := repo.CreateSession(ctx, expired); err != nil {
		t.Fatalf("CreateSession expired: %v", err)
	}

	if err := repo.UpdateUserProfile(ctx, authrepo.UpdateUserProfileInput{
		ID: user.ID, Username: "patty_new", Name: "Pat", FirstName: "New", LastName: "Name",
		AvatarURL: "https://example.com/a.png", Bio: "hello", BannerURL: "https://example.com/b.png",
	}); err != nil {
		t.Fatalf("UpdateUserProfile: %v", err)
	}
	verifiedAt := time.Now()
	if err := repo.SetEmailVerified(ctx, user.ID, verifiedAt); err != nil {
		t.Fatalf("SetEmailVerified: %v", err)
	}
	updated, err := repo.GetUserByID(ctx, user.ID)
	if err != nil || updated.FirstName.String != "New" || !updated.EmailVerifiedAt.Valid {
		t.Fatalf("updated user = (%+v, %v)", updated, err)
	}

	if err := repo.UpdateUserProfile(ctx, authrepo.UpdateUserProfileInput{ID: user.ID, Name: "Patricia"}); err != nil {
		t.Fatalf("UpdateUserProfile name only: %v", err)
	}
	renamed, err := repo.GetUserByID(ctx, user.ID)
	if err != nil || renamed.Name.String != "Patricia" || renamed.FirstName.String != "New" || renamed.LastName.String != "Name" ||
		renamed.Username != "patty_new" || renamed.AvatarURL.String != "https://example.com/a.png" ||
		renamed.Bio.String != "hello" || renamed.BannerURL.String != "https://example.com/b.png" {
		t.Fatalf("renamed user = (%+v, %v), want only name changed", renamed, err)
	}
	byUsername, err := repo.GetUserByUsername(ctx, "patty_new")
	if err != nil || byUsername.ID != user.ID {
		t.Fatalf("GetUserByUsername after rename = (%+v, %v)", byUsername, err)
	}

	deleted, err := repo.CleanupExpiredSessions(ctx, 10)
	if err != nil || deleted != 1 {
		t.Fatalf("CleanupExpiredSessions = (%d, %v), want 1", deleted, err)
	}
}

func TestCreateAuthIdentityAndQueriesWithTx(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()
	user := testUser("ivy@example.com")
	session := testSession(user.ID, time.Now().Add(time.Hour))
	if err := repo.RegisterUser(ctx, user, session, uuid.New()); err != nil {
		t.Fatalf("RegisterUser: %v", err)
	}

	identity := authmodels.Identity{
		ID: uuid.New(), UserID: user.ID, Provider: authmodels.ProviderGitHub,
		ProviderAccountID: "gh-42",
		ProviderEmail:     sql.NullString{String: "ivy@example.com", Valid: true},
	}
	if err := repo.CreateAuthIdentity(ctx, identity); err != nil {
		t.Fatalf("CreateAuthIdentity: %v", err)
	}
	got, err := repo.GetAuthIdentity(ctx, authmodels.ProviderGitHub, "gh-42")
	if err != nil || got.ID != identity.ID {
		t.Fatalf("GetAuthIdentity = (%+v, %v)", got, err)
	}

	fixture := support.Postgres(t)
	tx, err := fixture.Pool.Begin(ctx)
	if err != nil {
		t.Fatalf("Begin: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	queries := sqlc.New(fixture.Pool).WithTx(tx)
	viaTx, err := queries.GetUserByID(ctx, user.ID)
	if err != nil || viaTx.Email != "ivy@example.com" {
		t.Fatalf("WithTx GetUserByID = (%+v, %v)", viaTx, err)
	}
}
