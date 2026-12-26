package services_test

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	eventmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/events"
	interactionmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/interactions"
	eventsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/events"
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

type fakeEventRepository struct {
	appended    []eventmodels.OutboxEvent
	seqs        map[string]int64
	seqErr      error
	seqOverride *int64
}

func (f *fakeEventRepository) Append(_ context.Context, event eventmodels.OutboxEvent) (eventmodels.OutboxEvent, error) {
	f.appended = append(f.appended, event)
	return event, nil
}

func (f *fakeEventRepository) NextSeq(_ context.Context, aggregateID string) (int64, error) {
	if f.seqErr != nil {
		return 0, f.seqErr
	}
	if f.seqOverride != nil {
		return *f.seqOverride, nil
	}
	if f.seqs == nil {
		f.seqs = map[string]int64{}
	}
	f.seqs[aggregateID]++
	return f.seqs[aggregateID], nil
}

func (f *fakeEventRepository) Event(context.Context, string) (eventmodels.OutboxEvent, error) {
	return eventmodels.OutboxEvent{}, models.ErrNotFound
}

func (f *fakeEventRepository) Claim(context.Context, eventsrepo.ClaimInput) ([]eventmodels.OutboxEvent, error) {
	return nil, nil
}

func (f *fakeEventRepository) MarkPublished(context.Context, string, string) error { return nil }
func (f *fakeEventRepository) MarkFailed(context.Context, string, string, error) error {
	return nil
}
func (f *fakeEventRepository) ResetForReplay(context.Context, string) error { return nil }
func (f *fakeEventRepository) ListDead(context.Context, eventsrepo.DeadInput) (eventsrepo.DeadPage, error) {
	return eventsrepo.DeadPage{}, nil
}

type fakeTransactor struct{}

func (fakeTransactor) WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

func newInteractionService(repo *fakeInteractionRepository) interactionservice.InteractionService {
	return newInteractionServiceWithEvents(repo, &fakeEventRepository{})
}

func newInteractionServiceWithEvents(repo *fakeInteractionRepository, events *fakeEventRepository) interactionservice.InteractionService {
	return interactionservice.NewInteractionService(interactionservice.InteractionDependencies{Interactions: repo, Events: events, Tx: fakeTransactor{}})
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

	service := newInteractionService(&fakeInteractionRepository{
		findByUserPostKind: func(_ context.Context, _ string, _ string, _ interactionmodels.Kind) (interactionmodels.PostInteraction, error) {
			return interactionmodels.PostInteraction{}, boom
		},
	})
	if _, err := service.ToggleLike(context.Background(), "user-1", "post-1"); !errors.Is(err, boom) {
		t.Errorf("ToggleLike find err = %v, want %v", err, boom)
	}

	service = newInteractionService(&fakeInteractionRepository{
		record: func(_ context.Context, _ interactionmodels.PostInteraction) (interactionmodels.PostInteraction, error) {
			return interactionmodels.PostInteraction{}, boom
		},
	})
	if _, err := service.ToggleSave(context.Background(), "user-1", "post-1"); !errors.Is(err, boom) {
		t.Errorf("ToggleSave record err = %v, want %v", err, boom)
	}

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

func decodeInteractedPayload(t *testing.T, event eventmodels.OutboxEvent) eventmodels.UserInteractedPayload {
	t.Helper()
	var payload eventmodels.UserInteractedPayload
	if err := json.Unmarshal([]byte(event.PayloadJSON), &payload); err != nil {
		t.Fatalf("decode payload %q: %v", event.PayloadJSON, err)
	}
	return payload
}

func TestRecordViewAppendsOnlyForNewInteraction(t *testing.T) {
	ctx := context.Background()

	events := &fakeEventRepository{}
	service := newInteractionServiceWithEvents(&fakeInteractionRepository{}, events)
	if err := service.RecordView(ctx, "user-1", "post-1"); err != nil {
		t.Fatalf("RecordView: %v", err)
	}
	if len(events.appended) != 1 {
		t.Fatalf("appended events = %d, want 1 for a first view", len(events.appended))
	}
	event := events.appended[0]
	payload := decodeInteractedPayload(t, event)
	if event.Type != eventmodels.EventTypeUserInteracted || event.Topic != eventmodels.TopicUserInteracted ||
		event.AggregateID != "user-1" || event.Key != "user-1" || event.Seq != 1 ||
		payload.UserID != "user-1" || payload.PostID != "post-1" || payload.Kind != interactionmodels.KindView {
		t.Errorf("event = %+v payload = %+v, want user.interacted view seq 1 for user-1", event, payload)
	}

	repeatEvents := &fakeEventRepository{}
	repeat := newInteractionServiceWithEvents(&fakeInteractionRepository{
		record: func(_ context.Context, in interactionmodels.PostInteraction) (interactionmodels.PostInteraction, error) {
			in.ID = "interaction-1"
			return in, nil
		},
	}, repeatEvents)
	if err := repeat.RecordView(ctx, "user-1", "post-1"); err != nil {
		t.Fatalf("RecordView repeat: %v", err)
	}
	if len(repeatEvents.appended) != 0 {
		t.Errorf("appended events = %+v, want none for a repeat view", repeatEvents.appended)
	}
}

func TestToggleOffAppendsNothing(t *testing.T) {
	events := &fakeEventRepository{}
	service := newInteractionServiceWithEvents(&fakeInteractionRepository{
		findByUserPostKind: existingInteraction(interactionmodels.KindLike),
	}, events)

	on, err := service.ToggleLike(context.Background(), "user-1", "post-1")
	if err != nil || on {
		t.Fatalf("ToggleLike off = (%v, %v), want (false, nil)", on, err)
	}
	if len(events.appended) != 0 {
		t.Errorf("appended events = %+v, want none when toggling off", events.appended)
	}
}

func TestViewAndLikeBothAppend(t *testing.T) {
	ctx := context.Background()
	events := &fakeEventRepository{}
	service := newInteractionServiceWithEvents(&fakeInteractionRepository{}, events)

	if err := service.RecordView(ctx, "user-1", "post-1"); err != nil {
		t.Fatalf("RecordView: %v", err)
	}
	on, err := service.ToggleLike(ctx, "user-1", "post-1")
	if err != nil || !on {
		t.Fatalf("ToggleLike = (%v, %v), want (true, nil)", on, err)
	}
	if len(events.appended) != 2 {
		t.Fatalf("appended events = %d, want view and like both held", len(events.appended))
	}
	viewPayload := decodeInteractedPayload(t, events.appended[0])
	likePayload := decodeInteractedPayload(t, events.appended[1])
	if viewPayload.Kind != interactionmodels.KindView || events.appended[0].Seq != 1 {
		t.Errorf("first event = %+v, want view seq 1", events.appended[0])
	}
	if likePayload.Kind != interactionmodels.KindLike || events.appended[1].Seq != 2 {
		t.Errorf("second event = %+v, want like seq 2", events.appended[1])
	}
}

func TestRecordEventFailuresPropagate(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("boom")

	seqService := newInteractionServiceWithEvents(&fakeInteractionRepository{}, &fakeEventRepository{seqErr: boom})
	if err := seqService.RecordView(ctx, "user-1", "post-1"); !errors.Is(err, boom) {
		t.Errorf("RecordView seq failure = %v, want boom", err)
	}

	zeroSeq := int64(0)
	eventService := newInteractionServiceWithEvents(&fakeInteractionRepository{}, &fakeEventRepository{seqOverride: &zeroSeq})
	if err := eventService.RecordView(ctx, "user-1", "post-1"); err == nil {
		t.Error("RecordView with a zero seq = nil error, want the event refusal")
	}
}
