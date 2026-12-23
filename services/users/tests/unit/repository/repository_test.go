package repository_test

import (
	"context"
	"errors"
	"testing"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/repository"
)

func TestRepositoriesWithSavepointWithoutScopeRunsInline(t *testing.T) {
	repos := repository.Repositories{}
	ran := false
	err := repos.WithSavepoint(context.Background(), func(got repository.Repositories) error {
		ran = true
		return nil
	})
	if err != nil || !ran {
		t.Fatalf("WithSavepoint = (%v, ran=%v), want fn ran without error", err, ran)
	}

	boom := errors.New("boom")
	err = repos.WithSavepoint(context.Background(), func(repository.Repositories) error { return boom })
	if !errors.Is(err, boom) {
		t.Fatalf("WithSavepoint error = %v, want boom propagated", err)
	}
}
