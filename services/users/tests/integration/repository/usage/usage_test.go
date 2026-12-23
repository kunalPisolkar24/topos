package usage_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"

	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/db/sqlc"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/repository"
	"github.com/kunalPisolkar24/detectAI/services/users/tests/integration/support"
)

func TestMain(m *testing.M) {
	support.Main(m)
}

func newRepoWithUser(t *testing.T) (*repository.Postgres, uuid.UUID) {
	t.Helper()
	fixture := support.Postgres(t)
	support.ResetPostgres(t, fixture.Pool)
	repo := repository.New(sqlc.New(fixture.Pool), fixture.Pool)

	user := authmodels.User{
		ID:           uuid.New(),
		Email:        "usage@example.com",
		PasswordHash: sql.NullString{String: "hash", Valid: true},
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	session := authmodels.Session{
		ID: uuid.New(), UserID: user.ID,
		ExpiresAt: time.Now().Add(time.Hour), CreatedAt: time.Now(),
		DeviceType: "desktop",
	}
	if err := repo.RegisterUser(context.Background(), user, session, uuid.New()); err != nil {
		t.Fatalf("RegisterUser: %v", err)
	}
	return repo, user.ID
}

func TestConsumeAndGetUsage(t *testing.T) {
	repo, userID := newRepoWithUser(t)
	ctx := context.Background()
	day := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)

	view, err := repo.GetUsage(ctx, userID, day, 2)
	if err != nil || view.DailyCount != 0 || view.Remaining != 2 {
		t.Fatalf("initial GetUsage = (%+v, %v)", view, err)
	}

	for i := 1; i <= 2; i++ {
		decision, err := repo.ConsumeUsage(ctx, userID, day, 2)
		if err != nil || !decision.Allowed || decision.DailyCount != i {
			t.Fatalf("Consume %d = (%+v, %v)", i, decision, err)
		}
	}

	refused, err := repo.ConsumeUsage(ctx, userID, day, 2)
	if err != nil || refused.Allowed || refused.DailyCount != 2 {
		t.Fatalf("third Consume = (%+v, %v), want refused at 2", refused, err)
	}

	view, err = repo.GetUsage(ctx, userID, day, 2)
	if err != nil || view.Remaining != 0 || view.TotalCount != 2 {
		t.Fatalf("exhausted GetUsage = (%+v, %v)", view, err)
	}

	nextDay := day.AddDate(0, 0, 1)
	rolled, err := repo.ConsumeUsage(ctx, userID, nextDay, 2)
	if err != nil || !rolled.Allowed || rolled.DailyCount != 1 || rolled.TotalCount != 3 {
		t.Fatalf("next-day Consume = (%+v, %v)", rolled, err)
	}
}

func TestUnlimitedUsage(t *testing.T) {
	repo, userID := newRepoWithUser(t)
	ctx := context.Background()
	day := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)

	for i := 0; i < 3; i++ {
		decision, err := repo.ConsumeUsage(ctx, userID, day, 0)
		if err != nil || !decision.Allowed {
			t.Fatalf("unlimited Consume %d = (%+v, %v)", i, decision, err)
		}
	}
	view, err := repo.GetUsage(ctx, userID, day, 0)
	if err != nil || view.Remaining != -1 || view.DailyCount != 3 {
		t.Fatalf("unlimited GetUsage = (%+v, %v), want remaining -1", view, err)
	}
}
