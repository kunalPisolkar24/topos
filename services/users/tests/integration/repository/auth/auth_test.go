package auth_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/db/sqlc"
	authrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/tests/integration/support"
)

func TestMain(m *testing.M) {
	support.Main(m)
}

func TestRegisterOAuthUserAndIdentities(t *testing.T) {
	repo := support.NewRepo(t)
	ctx := context.Background()
	user := support.TestUser("grace@example.com")
	session := support.TestSession(user.ID, time.Now().Add(time.Hour))

	verifiedAt := time.Now()
	err := repo.RegisterOAuthUser(ctx, authrepo.RegisterOAuthUserInput{User: user, Session: session, IdentityID: uuid.New(), EmailVerifiedAt: verifiedAt, Provider: authmodels.ProviderGoogle, ProviderAccountID: "google-123"})
	if err != nil {
		t.Fatalf("RegisterOAuthUser: %v", err)
	}

	identity, err := repo.GetAuthIdentity(ctx, authmodels.ProviderGoogle, "google-123")
	if err != nil || identity.UserID != user.ID {
		t.Fatalf("GetAuthIdentity = (%+v, %v)", identity, err)
	}
	if _, err := repo.GetAuthIdentity(ctx, authmodels.ProviderGoogle, "google-missing"); !errors.Is(err, models.ErrNotFound) {
		t.Fatalf("missing identity error = %v, want ErrNotFound", err)
	}
	identities, err := repo.ListAuthIdentitiesForUser(ctx, user.ID)
	if err != nil || len(identities) != 1 {
		t.Fatalf("ListAuthIdentitiesForUser = (%+v, %v), want 1", identities, err)
	}
}

func TestCreateAuthIdentityAndQueriesWithTx(t *testing.T) {
	repo := support.NewRepo(t)
	ctx := context.Background()
	user := support.TestUser("ivy@example.com")
	session := support.TestSession(user.ID, time.Now().Add(time.Hour))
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
