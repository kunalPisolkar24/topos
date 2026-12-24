package services_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	interactionmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/interactions"
	interactionservice "github.com/kunalPisolkar24/topos/services/content/internal/services/interactions"
)

type fakeInteractionRepository struct {
	record             func(ctx context.Context, in interactionmodels.PostInteraction) (interactionmodels.PostInteraction, error)
	findByUserPostKind func(ctx context.Context, userID, postID string, kind interactionmodels.Kind) (interactionmodels.PostInteraction, error)
	deleteInteraction  func(ctx context.Context, id string) error
	listStates         func(ctx context.Context, userID string, postIDs []string) (map[string]interactionmodels.State, error)

	calls []string
}

func (f *fakeInteractionRepository) Record(ctx context.Context, in interactionmodels.PostInteraction) (interactionmodels.PostInteraction, error) {
	f.calls = append(f.calls, "Record")
	if f.record == nil {
		return in, nil
	}
	return f.record(ctx, in)
}

func (f *fakeInteractionRepository) FindByUserPostAndKind(ctx context.Context, userID, postID string, kind interactionmodels.Kind) (interactionmodels.PostInteraction, error) {
	f.calls = append(f.calls, "FindByUserPostAndKind")
	if f.findByUserPostKind == nil {
		return interactionmodels.PostInteraction{}, models.ErrNotFound
	}
	return f.findByUserPostKind(ctx, userID, postID, kind)
}

func (f *fakeInteractionRepository) DeleteInteraction(ctx context.Context, id string) error {
	f.calls = append(f.calls, "DeleteInteraction")
	if f.deleteInteraction == nil {
		return nil
	}
	return f.deleteInteraction(ctx, id)
}

func (f *fakeInteractionRepository) ListStates(ctx context.Context, userID string, postIDs []string) (map[string]interactionmodels.State, error) {
	f.calls = append(f.calls, "ListStates")
	if f.listStates == nil {
		return map[string]interactionmodels.State{}, nil
	}
	return f.listStates(ctx, userID, postIDs)
}

func newInteractionService(repo *fakeInteractionRepository) interactionservice.InteractionService {
	return interactionservice.NewInteractionService(interactionservice.InteractionDependencies{Interactions: repo})
}

func existingInteraction(kind interactionmodels.Kind) func(context.Context, string, string, interactionmodels.Kind) (interactionmodels.PostInteraction, error) {
	return func(_ context.Context, userID, postID string, _ interactionmodels.Kind) (interactionmodels.PostInteraction, error) {
		return interactionmodels.PostInteraction{ID: "interaction-1", UserID: userID, PostID: postID, Kind: kind}, nil
	}
}

func TestRecordView(t *testing.T) {
	var captured interactionmodels.PostInteraction
	repo := &fakeInteractionRepository{
		record: func(_ context.Context, in interactionmodels.PostInteraction) (interactionmodels.PostInteraction, error) {
			captured = in
			return in, nil
		},
	}
	service := newInteractionService(repo)

	if err := service.RecordView(context.Background(), " user-1 ", "post-1"); err != nil {
		t.Fatalf("RecordView: %v", err)
	}
	if captured.UserID != "user-1" || captured.PostID != "post-1" || captured.Kind != interactionmodels.KindView {
		t.Errorf("recorded = %+v, want the trimmed view triple", captured)
	}
}

func TestRecordViewValidationAndErrors(t *testing.T) {
	repo := &fakeInteractionRepository{}
	service := newInteractionService(repo)

	for name, tc := range map[string]struct{ userID, postID string }{
		"blank user": {userID: "  ", postID: "post-1"},
		"blank post": {userID: "user-1", postID: ""},
	} {
		t.Run(name, func(t *testing.T) {
			if err := service.RecordView(context.Background(), tc.userID, tc.postID); err == nil {
				t.Fatalf("RecordView(%q, %q) = nil error, want a validation failure", tc.userID, tc.postID)
			}
		})
	}
	if len(repo.calls) != 0 {
		t.Errorf("calls = %v, want no repository calls on invalid input", repo.calls)
	}

	failing := newInteractionService(&fakeInteractionRepository{
		record: func(_ context.Context, _ interactionmodels.PostInteraction) (interactionmodels.PostInteraction, error) {
			return interactionmodels.PostInteraction{}, errors.New("mongo down")
		},
	})
	if err := failing.RecordView(context.Background(), "user-1", "post-1"); err == nil {
		t.Error("RecordView with failing repository = nil error, want the failure")
	}
}

func TestToggleAbsentRecordsAndAnswersTrue(t *testing.T) {
	for name, tc := range map[string]struct {
		toggle func(interactionservice.InteractionService, context.Context, string, string) (bool, error)
		kind   interactionmodels.Kind
	}{
		"like": {toggle: interactionservice.InteractionService.ToggleLike, kind: interactionmodels.KindLike},
		"save": {toggle: interactionservice.InteractionService.ToggleSave, kind: interactionmodels.KindSave},
	} {
		t.Run(name, func(t *testing.T) {
			var captured interactionmodels.PostInteraction
			repo := &fakeInteractionRepository{
				record: func(_ context.Context, in interactionmodels.PostInteraction) (interactionmodels.PostInteraction, error) {
					captured = in
					return in, nil
				},
			}
			service := newInteractionService(repo)

			on, err := tc.toggle(service, context.Background(), "user-1", "post-1")
			if err != nil {
				t.Fatalf("toggle: %v", err)
			}
			if !on {
				t.Errorf("toggle = false, want true for a newly recorded interaction")
			}
			if captured.Kind != tc.kind {
				t.Errorf("recorded kind = %q, want %q", captured.Kind, tc.kind)
			}
			if want := []string{"FindByUserPostAndKind", "Record"}; !slices.Equal(repo.calls, want) {
				t.Errorf("calls = %v, want %v", repo.calls, want)
			}
		})
	}
}

func TestTogglePresentDeletesAndAnswersFalse(t *testing.T) {
	for name, tc := range map[string]struct {
		toggle func(interactionservice.InteractionService, context.Context, string, string) (bool, error)
		kind   interactionmodels.Kind
	}{
		"like": {toggle: interactionservice.InteractionService.ToggleLike, kind: interactionmodels.KindLike},
		"save": {toggle: interactionservice.InteractionService.ToggleSave, kind: interactionmodels.KindSave},
	} {
		t.Run(name, func(t *testing.T) {
			var deletedID string
			repo := &fakeInteractionRepository{
				findByUserPostKind: existingInteraction(tc.kind),
				deleteInteraction: func(_ context.Context, id string) error {
					deletedID = id
					return nil
				},
			}
			service := newInteractionService(repo)

			on, err := tc.toggle(service, context.Background(), "user-1", "post-1")
			if err != nil {
				t.Fatalf("toggle: %v", err)
			}
			if on {
				t.Errorf("toggle = true, want false for a removed interaction")
			}
			if deletedID != "interaction-1" {
				t.Errorf("deleted id = %q, want the found interaction", deletedID)
			}
			if want := []string{"FindByUserPostAndKind", "DeleteInteraction"}; !slices.Equal(repo.calls, want) {
				t.Errorf("calls = %v, want %v", repo.calls, want)
			}
		})
	}
}

func TestToggleDeleteRaceAnswersFalse(t *testing.T) {
	repo := &fakeInteractionRepository{
		findByUserPostKind: existingInteraction(interactionmodels.KindLike),
		deleteInteraction: func(_ context.Context, _ string) error {
			return models.ErrNotFound
		},
	}
	service := newInteractionService(repo)

	on, err := service.ToggleLike(context.Background(), "user-1", "post-1")
	if err != nil {
		t.Fatalf("ToggleLike racing a concurrent untoggle: %v", err)
	}
	if on {
		t.Errorf("ToggleLike = true, want false when the interaction is already gone")
	}
}

func TestToggleErrorsPropagate(t *testing.T) {
	boom := errors.New("mongo down")

	// Find fails with a non-NotFound error.
	service := newInteractionService(&fakeInteractionRepository{
		findByUserPostKind: func(_ context.Context, _ string, _ string, _ interactionmodels.Kind) (interactionmodels.PostInteraction, error) {
			return interactionmodels.PostInteraction{}, boom
		},
	})
	if _, err := service.ToggleLike(context.Background(), "user-1", "post-1"); !errors.Is(err, boom) {
		t.Errorf("ToggleLike find err = %v, want %v", err, boom)
	}

	// Record fails.
	service = newInteractionService(&fakeInteractionRepository{
		record: func(_ context.Context, _ interactionmodels.PostInteraction) (interactionmodels.PostInteraction, error) {
			return interactionmodels.PostInteraction{}, boom
		},
	})
	if _, err := service.ToggleSave(context.Background(), "user-1", "post-1"); !errors.Is(err, boom) {
		t.Errorf("ToggleSave record err = %v, want %v", err, boom)
	}

	// Delete fails with a non-NotFound error.
	service = newInteractionService(&fakeInteractionRepository{
		findByUserPostKind: existingInteraction(interactionmodels.KindLike),
		deleteInteraction: func(_ context.Context, _ string) error {
			return boom
		},
	})
	if _, err := service.ToggleLike(context.Background(), "user-1", "post-1"); !errors.Is(err, boom) {
		t.Errorf("ToggleLike delete err = %v, want %v", err, boom)
	}
}

func TestToggleValidation(t *testing.T) {
	repo := &fakeInteractionRepository{}
	service := newInteractionService(repo)

	if _, err := service.ToggleLike(context.Background(), "", "post-1"); err == nil {
		t.Error("ToggleLike with blank user = nil error, want a validation failure")
	}
	if _, err := service.ToggleSave(context.Background(), "user-1", "  "); err == nil {
		t.Error("ToggleSave with blank post = nil error, want a validation failure")
	}
	if len(repo.calls) != 0 {
		t.Errorf("calls = %v, want no repository calls on invalid input", repo.calls)
	}
}

func TestStates(t *testing.T) {
	var capturedUser string
	var capturedIDs []string
	repo := &fakeInteractionRepository{
		listStates: func(_ context.Context, userID string, postIDs []string) (map[string]interactionmodels.State, error) {
			capturedUser = userID
			capturedIDs = postIDs
			return map[string]interactionmodels.State{
				"post-1": {Viewed: true, Liked: true},
				"post-2": {Saved: true},
			}, nil
		},
	}
	service := newInteractionService(repo)

	states, err := service.States(context.Background(), " user-1 ", []string{"post-1", "", "post-2", "post-1", "  "})
	if err != nil {
		t.Fatalf("States: %v", err)
	}
	if capturedUser != "user-1" {
		t.Errorf("repository user = %q, want the trimmed user", capturedUser)
	}
	if !slices.Equal(capturedIDs, []string{"post-1", "post-2"}) {
		t.Errorf("repository ids = %v, want deduped [post-1 post-2]", capturedIDs)
	}
	if got := states["post-1"]; got != (interactionmodels.State{Viewed: true, Liked: true}) {
		t.Errorf("post-1 state = %+v, want viewed+liked", got)
	}
	if got := states["post-2"]; got != (interactionmodels.State{Saved: true}) {
		t.Errorf("post-2 state = %+v, want saved only", got)
	}
}

func TestStatesValidationAndShortCircuit(t *testing.T) {
	repo := &fakeInteractionRepository{}
	service := newInteractionService(repo)

	if _, err := service.States(context.Background(), "  ", []string{"post-1"}); err == nil {
		t.Error("States with blank user = nil error, want a validation failure")
	}

	states, err := service.States(context.Background(), "user-1", []string{"", "  "})
	if err != nil {
		t.Fatalf("States with all-blank posts: %v", err)
	}
	if len(states) != 0 {
		t.Errorf("States all-blank = %v, want empty", states)
	}
	if len(repo.calls) != 0 {
		t.Errorf("calls = %v, want no repository calls", repo.calls)
	}

	failing := newInteractionService(&fakeInteractionRepository{
		listStates: func(_ context.Context, _ string, _ []string) (map[string]interactionmodels.State, error) {
			return nil, errors.New("mongo down")
		},
	})
	if _, err := failing.States(context.Background(), "user-1", []string{"post-1"}); err == nil {
		t.Error("States with failing repository = nil error, want the failure")
	}
}
