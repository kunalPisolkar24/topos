package users_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	usersrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/users"
	"github.com/kunalPisolkar24/detectAI/services/users/tests/integration/support"
)

func TestMain(m *testing.M) {
	support.Main(m)
}

func TestRegisterAndLookupUser(t *testing.T) {
	repo := support.NewRepo(t)
	ctx := context.Background()
	user := support.TestUser("ada@example.com")
	session := support.TestSession(user.ID, time.Now().Add(time.Hour))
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
	if _, err := repo.GetUserByEmail(ctx, "nobody@example.com"); !errors.Is(err, models.ErrNotFound) {
		t.Fatalf("missing by-email error = %v, want ErrNotFound", err)
	}
	if _, err := repo.GetUserByUsername(ctx, "nobody"); !errors.Is(err, models.ErrNotFound) {
		t.Fatalf("missing by-username error = %v, want ErrNotFound", err)
	}
	if _, err := repo.GetCredentialsByEmail(ctx, "nobody@example.com"); !errors.Is(err, models.ErrNotFound) {
		t.Fatalf("missing credentials error = %v, want ErrNotFound", err)
	}
}

func TestProfileVerificationAndCleanup(t *testing.T) {
	repo := support.NewRepo(t)
	ctx := context.Background()
	user := support.TestUser("pat@example.com")
	live := support.TestSession(user.ID, time.Now().Add(time.Hour))
	if err := repo.RegisterUser(ctx, user, live, uuid.New()); err != nil {
		t.Fatalf("RegisterUser: %v", err)
	}
	expired := support.TestSession(user.ID, time.Now().Add(-time.Hour))
	if err := repo.CreateSession(ctx, expired); err != nil {
		t.Fatalf("CreateSession expired: %v", err)
	}

	if err := repo.UpdateUserProfile(ctx, usersrepo.UpdateUserProfileInput{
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

	if err := repo.UpdateUserProfile(ctx, usersrepo.UpdateUserProfileInput{ID: user.ID, Name: "Patricia"}); err != nil {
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
