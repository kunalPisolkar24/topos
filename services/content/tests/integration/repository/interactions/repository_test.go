package repository_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	interactionmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/interactions"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/content/internal/repository"
	"github.com/kunalPisolkar24/topos/services/content/tests/integration/support"
)

const testDatabase = "content_db_test"

func TestMain(m *testing.M) {
	support.Main(m)
}

func newRepository(t *testing.T) *repository.Mongo {
	t.Helper()
	dbClient := support.ConnectMongo(t, testDatabase)
	repo, err := repository.New(support.TestContext(t), dbClient.Database(), observability.NullTelemetry{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return repo
}

func userID() string {
	return "user-" + uuid.NewString()
}

func postID() string {
	return "post-" + uuid.NewString()
}

func record(t *testing.T, repo *repository.Mongo, in interactionmodels.PostInteraction) interactionmodels.PostInteraction {
	t.Helper()
	stored, err := repo.Record(support.TestContext(t), in)
	if err != nil {
		t.Fatalf("Record(%+v): %v", in, err)
	}
	return stored
}

func assertErrorIs(t *testing.T, err error, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Fatalf("err = %v, want %v", err, target)
	}
}

func TestNewEnsuresInteractionIndexes(t *testing.T) {
	newRepository(t)

	names := support.IndexNames(t, testDatabase, "post_interactions")
	for _, want := range []string{"user_id_post_id_kind_unique", "user_id_created_at"} {
		if !names[want] {
			t.Errorf("post_interactions indexes = %v, want %q present", names, want)
		}
	}
	keys := support.IndexKeys(t, testDatabase, "post_interactions")
	if !keys["user_id:1,post_id:1,kind:1"] {
		t.Errorf("post_interactions index keys = %v, want the unique triple index", keys)
	}
}

func TestRecordFillsIDAndTimestamp(t *testing.T) {
	repo := newRepository(t)
	user, post := userID(), postID()

	stored := record(t, repo, interactionmodels.PostInteraction{
		UserID: user,
		PostID: post,
		Kind:   interactionmodels.KindLike,
	})
	if stored.ID == "" {
		t.Errorf("stored id = %q, want a server id", stored.ID)
	}
	if stored.CreatedAt.IsZero() {
		t.Errorf("created_at = %v, want a stamped timestamp", stored.CreatedAt)
	}
	if stored.UserID != user || stored.PostID != post || stored.Kind != interactionmodels.KindLike {
		t.Errorf("stored = %+v, want the recorded triple", stored)
	}
}

func TestRecordIsIdempotent(t *testing.T) {
	repo := newRepository(t)
	user, post := userID(), postID()
	firstAt := time.Date(2026, 12, 24, 10, 0, 0, 123456000, time.UTC)

	first := record(t, repo, interactionmodels.PostInteraction{
		UserID: user, PostID: post, Kind: interactionmodels.KindView, CreatedAt: firstAt,
	})
	second := record(t, repo, interactionmodels.PostInteraction{
		ID: "ignored-" + uuid.NewString(), UserID: user, PostID: post,
		Kind: interactionmodels.KindView, CreatedAt: firstAt.Add(time.Hour),
	})
	if second.ID != first.ID {
		t.Errorf("second id = %q, want the first document %q", second.ID, first.ID)
	}
	if !second.CreatedAt.Equal(first.CreatedAt) {
		t.Errorf("second created_at = %v, want the first write %v", second.CreatedAt, first.CreatedAt)
	}

	save := record(t, repo, interactionmodels.PostInteraction{
		UserID: user, PostID: post, Kind: interactionmodels.KindSave,
	})
	if save.ID == first.ID {
		t.Errorf("save id = %q, want a distinct document from the view", save.ID)
	}
}

func TestRecordRejectsInvalidInteractions(t *testing.T) {
	repo := newRepository(t)

	for name, in := range map[string]interactionmodels.PostInteraction{
		"blank user": {UserID: "  ", PostID: postID(), Kind: interactionmodels.KindLike},
		"blank post": {UserID: userID(), PostID: "", Kind: interactionmodels.KindLike},
		"bad kind":   {UserID: userID(), PostID: postID(), Kind: "love"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := repo.Record(support.TestContext(t), in)
			var validationErr *interactionmodels.ValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("Record err = %v, want a ValidationError", err)
			}
		})
	}
}

func TestFindByUserPostAndKind(t *testing.T) {
	repo := newRepository(t)
	user, post := userID(), postID()
	stored := record(t, repo, interactionmodels.PostInteraction{
		UserID: user, PostID: post, Kind: interactionmodels.KindSave,
	})

	found, err := repo.FindByUserPostAndKind(support.TestContext(t), user, post, interactionmodels.KindSave)
	if err != nil {
		t.Fatalf("FindByUserPostAndKind: %v", err)
	}
	if found.ID != stored.ID {
		t.Errorf("found id = %q, want %q", found.ID, stored.ID)
	}

	_, err = repo.FindByUserPostAndKind(support.TestContext(t), user, post, interactionmodels.KindLike)
	assertErrorIs(t, err, models.ErrNotFound)
}

func TestDeleteInteraction(t *testing.T) {
	repo := newRepository(t)
	user, post := userID(), postID()
	stored := record(t, repo, interactionmodels.PostInteraction{
		UserID: user, PostID: post, Kind: interactionmodels.KindLike,
	})

	if err := repo.DeleteInteraction(support.TestContext(t), stored.ID); err != nil {
		t.Fatalf("DeleteInteraction: %v", err)
	}
	_, err := repo.FindByUserPostAndKind(support.TestContext(t), user, post, interactionmodels.KindLike)
	assertErrorIs(t, err, models.ErrNotFound)

	err = repo.DeleteInteraction(support.TestContext(t), stored.ID)
	assertErrorIs(t, err, models.ErrNotFound)
}

func TestListStatesFoldsKinds(t *testing.T) {
	repo := newRepository(t)
	user, other := userID(), userID()
	viewed, saved, untouched := postID(), postID(), postID()

	record(t, repo, interactionmodels.PostInteraction{UserID: user, PostID: viewed, Kind: interactionmodels.KindView})
	record(t, repo, interactionmodels.PostInteraction{UserID: user, PostID: viewed, Kind: interactionmodels.KindLike})
	record(t, repo, interactionmodels.PostInteraction{UserID: user, PostID: saved, Kind: interactionmodels.KindSave})
	record(t, repo, interactionmodels.PostInteraction{UserID: other, PostID: viewed, Kind: interactionmodels.KindLike})

	states, err := repo.ListStates(support.TestContext(t), user, []string{viewed, saved, untouched})
	if err != nil {
		t.Fatalf("ListStates: %v", err)
	}
	if got := states[viewed]; got != (interactionmodels.State{Viewed: true, Liked: true}) {
		t.Errorf("viewed state = %+v, want viewed+liked", got)
	}
	if got := states[saved]; got != (interactionmodels.State{Saved: true}) {
		t.Errorf("saved state = %+v, want saved only", got)
	}
	if _, ok := states[untouched]; ok {
		t.Errorf("untouched state = %+v, want absent", states[untouched])
	}

	states, err = repo.ListStates(support.TestContext(t), other, []string{viewed, saved})
	if err != nil {
		t.Fatalf("ListStates other: %v", err)
	}
	if got := states[viewed]; got != (interactionmodels.State{Liked: true}) {
		t.Errorf("other viewed state = %+v, want liked only", got)
	}
	if _, ok := states[saved]; ok {
		t.Errorf("other saved state = %+v, want absent", states[saved])
	}

	states, err = repo.ListStates(support.TestContext(t), user, nil)
	if err != nil {
		t.Fatalf("ListStates empty: %v", err)
	}
	if len(states) != 0 {
		t.Errorf("empty states = %v, want none", states)
	}
}

func TestRecordIDCollisionWithAnotherTripleDoesNotSettle(t *testing.T) {
	repo := newRepository(t)
	ctx := support.TestContext(t)
	post := postID()
	id := uuid.NewString()
	record(t, repo, interactionmodels.PostInteraction{
		ID:     id,
		UserID: userID(),
		PostID: post,
		Kind:   interactionmodels.KindLike,
	})

	_, err := repo.Record(ctx, interactionmodels.PostInteraction{
		ID:     id,
		UserID: userID(),
		PostID: post,
		Kind:   interactionmodels.KindLike,
	})
	if err == nil {
		t.Fatal("Record with an id owned by another triple = nil error, want the unsettled write refusal")
	}
}

func TestCancelledContextSurfacesWrapErrors(t *testing.T) {
	repo := newRepository(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := repo.Record(ctx, interactionmodels.PostInteraction{
		UserID: userID(),
		PostID: postID(),
		Kind:   interactionmodels.KindLike,
	}); err == nil {
		t.Error("Record with a cancelled context = nil error, want a failure")
	}
	if _, err := repo.ListStates(ctx, userID(), []string{postID()}); err == nil {
		t.Error("ListStates with a cancelled context = nil error, want a failure")
	}
}
