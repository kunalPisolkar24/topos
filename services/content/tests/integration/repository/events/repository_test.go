package repository_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	eventmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/events"
	postmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/posts"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/content/internal/repository"
	eventsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/events"
	"github.com/kunalPisolkar24/topos/services/content/tests/integration/support"
)

func TestMain(m *testing.M) {
	support.Main(m)
}

func newRepository(t *testing.T) (*repository.Mongo, string) {
	t.Helper()
	database := "content_db_test_" + uuid.NewString()[:8]
	dbClient := support.ConnectMongo(t, database)
	repo, err := repository.New(support.TestContext(t), dbClient.Database(), observability.NullTelemetry{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return repo, database
}

func samplePost(aggregateID string, at time.Time) postmodels.Post {
	return postmodels.Post{
		ID:            aggregateID,
		Title:         "Title of " + aggregateID,
		Body:          "body of " + aggregateID,
		Tags:          []string{"golang"},
		SummaryStatus: postmodels.SummaryStatusPending,
		CreatedAt:     at,
		UpdatedAt:     at,
	}
}

func insertEvent(t *testing.T, repo *repository.Mongo, aggregateID string, at time.Time) eventmodels.OutboxEvent {
	t.Helper()
	ctx := support.TestContext(t)
	seq, err := repo.NextSeq(ctx, aggregateID)
	if err != nil {
		t.Fatalf("NextSeq(%s): %v", aggregateID, err)
	}
	event, err := eventmodels.NewPostEvent(eventmodels.EventTypePostCreated, samplePost(aggregateID, at), uuid.NewString(), seq, at)
	if err != nil {
		t.Fatalf("NewPostEvent: %v", err)
	}
	created, err := repo.Append(ctx, event)
	if err != nil {
		t.Fatalf("Append: %v", err)
	}
	return created
}

func rawUpdateEvent(t *testing.T, database, id string, set bson.M) {
	t.Helper()
	db := support.ConnectMongo(t, database).Database()
	res, err := db.Collection("outbox_events").UpdateOne(support.TestContext(t),
		bson.M{"_id": id}, bson.M{"$set": set})
	if err != nil {
		t.Fatalf("raw update %s: %v", id, err)
	}
	if res.MatchedCount != 1 {
		t.Fatalf("raw update %s matched %d documents, want 1", id, res.MatchedCount)
	}
}

func assertErrorIs(t *testing.T, err error, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Fatalf("err = %v, want %v", err, target)
	}
}

func TestNewEnsuresOutboxIndexes(t *testing.T) {
	_, database := newRepository(t)

	names := support.IndexNames(t, database, "outbox_events")
	for _, want := range []string{
		"status_next_attempt_created",
		"status_created",
		"status_lease_expiry",
		"aggregate_seq_unique",
		"published_ttl",
		"dead_ttl",
	} {
		if !names[want] {
			t.Errorf("outbox_events indexes = %v, want %q present", names, want)
		}
	}
}

func TestNextSeqMonotonicPerAggregate(t *testing.T) {
	repo, _ := newRepository(t)
	ctx := support.TestContext(t)

	for want := int64(1); want <= 3; want++ {
		got, err := repo.NextSeq(ctx, "post-seq")
		if err != nil {
			t.Fatalf("NextSeq: %v", err)
		}
		if got != want {
			t.Errorf("NextSeq(post-seq) = %d, want %d", got, want)
		}
	}
	got, err := repo.NextSeq(ctx, "post-other")
	if err != nil {
		t.Fatalf("NextSeq(other): %v", err)
	}
	if got != 1 {
		t.Errorf("NextSeq(post-other) = %d, want a fresh sequence at 1", got)
	}
}

func TestCreateRejectsDuplicateAggregateSeq(t *testing.T) {
	repo, _ := newRepository(t)
	ctx := support.TestContext(t)
	at := time.Now().Add(-time.Minute)

	created := insertEvent(t, repo, "post-dup", at)
	dupe := created
	dupe.ID = uuid.NewString()
	if _, err := repo.Append(ctx, dupe); err == nil {
		t.Fatalf("Append(duplicate seq) err = nil, want ErrConflict")
	} else {
		assertErrorIs(t, err, models.ErrConflict)
	}
}

func TestClaimDuePendingOldestFirstWithLimit(t *testing.T) {
	repo, _ := newRepository(t)
	ctx := support.TestContext(t)
	base := time.Now().Add(-10 * time.Minute)

	oldest := insertEvent(t, repo, "post-claim", base)
	middle := insertEvent(t, repo, "post-claim", base.Add(time.Minute))
	newest := insertEvent(t, repo, "post-claim", base.Add(2*time.Minute))
	future := insertEvent(t, repo, "post-claim-future", time.Now().Add(time.Hour))

	claimed, err := repo.Claim(ctx, eventsrepo.ClaimInput{ClaimedBy: "relay-1", Lease: time.Minute, Limit: 2})
	if err != nil {
		t.Fatalf("Claim: %v", err)
	}
	if len(claimed) != 2 || claimed[0].ID != oldest.ID || claimed[1].ID != middle.ID {
		t.Fatalf("Claim(limit=2) = %v, want [oldest middle]", claimed)
	}
	for _, event := range claimed {
		if event.Status != eventmodels.OutboxStatusClaimed || event.ClaimedBy != "relay-1" || event.LeaseExpiresAt == nil {
			t.Errorf("claimed event = (%q, %q, %v), want CLAIMED by relay-1 with a lease", event.Status, event.ClaimedBy, event.LeaseExpiresAt)
		}
		if err := event.Validate(); err != nil {
			t.Errorf("claimed event Validate() = %v, want nil", err)
		}
	}

	claimed, err = repo.Claim(ctx, eventsrepo.ClaimInput{ClaimedBy: "relay-2", Lease: time.Minute, Limit: 10})
	if err != nil {
		t.Fatalf("Claim(second): %v", err)
	}
	if len(claimed) != 1 || claimed[0].ID != newest.ID {
		t.Fatalf("Claim(second) = %v, want only the newest due event (future stays pending)", claimed)
	}

	stored, err := repo.Event(ctx, future.ID)
	if err != nil {
		t.Fatalf("Event(future): %v", err)
	}
	if stored.Status != eventmodels.OutboxStatusPending {
		t.Errorf("future event status = %q, want PENDING", stored.Status)
	}
}

func TestClaimSkipsLeasedAndReclaimsExpired(t *testing.T) {
	repo, database := newRepository(t)
	ctx := support.TestContext(t)
	created := insertEvent(t, repo, "post-lease", time.Now().Add(-time.Minute))

	first, err := repo.Claim(ctx, eventsrepo.ClaimInput{ClaimedBy: "relay-1", Lease: time.Minute, Limit: 1})
	if err != nil || len(first) != 1 {
		t.Fatalf("Claim(first) = %v, %v; want the event", first, err)
	}

	second, err := repo.Claim(ctx, eventsrepo.ClaimInput{ClaimedBy: "relay-2", Lease: time.Minute, Limit: 1})
	if err != nil {
		t.Fatalf("Claim(second): %v", err)
	}
	if len(second) != 0 {
		t.Fatalf("Claim(second) = %v, want empty while relay-1 holds the lease", second)
	}

	rawUpdateEvent(t, database, created.ID, bson.M{"lease_expires_at": time.Now().Add(-time.Second)})

	third, err := repo.Claim(ctx, eventsrepo.ClaimInput{ClaimedBy: "relay-2", Lease: time.Minute, Limit: 1})
	if err != nil {
		t.Fatalf("Claim(third): %v", err)
	}
	if len(third) != 1 || third[0].ID != created.ID || third[0].ClaimedBy != "relay-2" {
		t.Fatalf("Claim(third) = %v, want the event reclaimed by relay-2", third)
	}
}

func TestClaimConcurrentDisjoint(t *testing.T) {
	repo, _ := newRepository(t)
	ctx := support.TestContext(t)
	at := time.Now().Add(-time.Minute)

	want := make(map[string]bool)
	for i := 0; i < 20; i++ {
		aggregate := fmt.Sprintf("post-concurrent-%s", uuid.NewString()[:8])
		want[insertEvent(t, repo, aggregate, at).ID] = true
	}

	claimedCh := make(chan string, 20)
	var wg sync.WaitGroup
	for r := 0; r < 4; r++ {
		wg.Add(1)
		go func(relay string) {
			defer wg.Done()
			batch, err := repo.Claim(ctx, eventsrepo.ClaimInput{ClaimedBy: relay, Lease: time.Minute, Limit: 5})
			if err != nil {
				t.Errorf("Claim(%s): %v", relay, err)
				return
			}
			for _, event := range batch {
				claimedCh <- event.ID
			}
		}(fmt.Sprintf("relay-%d", r))
	}
	wg.Wait()
	close(claimedCh)

	seen := make(map[string]bool)
	for id := range claimedCh {
		if seen[id] {
			t.Errorf("event %s claimed twice", id)
		}
		seen[id] = true
	}

	for {
		batch, err := repo.Claim(ctx, eventsrepo.ClaimInput{ClaimedBy: "drainer", Lease: time.Minute, Limit: 500})
		if err != nil {
			t.Fatalf("Claim(drain): %v", err)
		}
		if len(batch) == 0 {
			break
		}
		for _, event := range batch {
			if seen[event.ID] {
				t.Errorf("event %s claimed twice (drain)", event.ID)
			}
			seen[event.ID] = true
		}
	}
	if len(seen) != len(want) {
		t.Errorf("claimed %d distinct events, want %d", len(seen), len(want))
	}
	for id := range want {
		if !seen[id] {
			t.Errorf("event %s never claimed", id)
		}
	}
}

func TestMarkPublishedConditionalOwner(t *testing.T) {
	repo, _ := newRepository(t)
	ctx := support.TestContext(t)
	created := insertEvent(t, repo, "post-publish", time.Now().Add(-time.Minute))
	if _, err := repo.Claim(ctx, eventsrepo.ClaimInput{ClaimedBy: "relay-1", Lease: time.Minute, Limit: 1}); err != nil {
		t.Fatalf("Claim: %v", err)
	}

	assertErrorIs(t, repo.MarkPublished(ctx, created.ID, "relay-2"), models.ErrConflict)
	stored, err := repo.Event(ctx, created.ID)
	if err != nil {
		t.Fatalf("Event: %v", err)
	}
	if stored.Status != eventmodels.OutboxStatusClaimed {
		t.Fatalf("status after wrong-owner mark = %q, want still CLAIMED", stored.Status)
	}

	if err := repo.MarkPublished(ctx, created.ID, "relay-1"); err != nil {
		t.Fatalf("MarkPublished: %v", err)
	}
	stored, err = repo.Event(ctx, created.ID)
	if err != nil {
		t.Fatalf("Event(after publish): %v", err)
	}
	if stored.Status != eventmodels.OutboxStatusPublished || stored.PublishedAt == nil {
		t.Errorf("after publish: (%q, %v), want PUBLISHED with published_at (retained for TTL)", stored.Status, stored.PublishedAt)
	}
	if err := stored.Validate(); err != nil {
		t.Errorf("Validate() = %v, want nil", err)
	}
}

func TestMarkFailedReschedulesThenSettlesDead(t *testing.T) {
	repo, database := newRepository(t)
	ctx := support.TestContext(t)
	created := insertEvent(t, repo, "post-fail", time.Now().Add(-time.Minute))

	claimOne := func() {
		t.Helper()
		batch, err := repo.Claim(ctx, eventsrepo.ClaimInput{ClaimedBy: "relay-1", Lease: time.Minute, Limit: 1})
		if err != nil || len(batch) != 1 {
			t.Fatalf("Claim = %v, %v; want the event", batch, err)
		}
	}

	claimOne()
	if err := repo.MarkFailed(ctx, created.ID, "relay-1", errors.New("broker unavailable")); err != nil {
		t.Fatalf("MarkFailed: %v", err)
	}
	stored, err := repo.Event(ctx, created.ID)
	if err != nil {
		t.Fatalf("Event: %v", err)
	}
	if stored.Status != eventmodels.OutboxStatusPending || stored.Attempts != 1 {
		t.Fatalf("after first failure: (%q, attempts %d), want PENDING/1", stored.Status, stored.Attempts)
	}
	if !stored.NextAttemptAt.After(time.Now()) {
		t.Errorf("next_attempt_at = %v, want rescheduled into the future", stored.NextAttemptAt)
	}

	for stored.Attempts < eventmodels.MaxAttempts {
		rawUpdateEvent(t, database, created.ID, bson.M{"next_attempt_at": time.Now().Add(-time.Second)})
		claimOne()
		if err := repo.MarkFailed(ctx, created.ID, "relay-1", errors.New("broker unavailable")); err != nil {
			t.Fatalf("MarkFailed: %v", err)
		}
		stored, err = repo.Event(ctx, created.ID)
		if err != nil {
			t.Fatalf("Event: %v", err)
		}
	}
	if stored.Status != eventmodels.OutboxStatusDead || stored.LastError == "" {
		t.Errorf("after cap: (%q, %q), want DEAD with last_error", stored.Status, stored.LastError)
	}
	if err := stored.Validate(); err != nil {
		t.Errorf("Validate() = %v, want nil", err)
	}
}

func TestResetForReplayOnlyFromDead(t *testing.T) {
	repo, database := newRepository(t)
	ctx := support.TestContext(t)
	created := insertEvent(t, repo, "post-replay", time.Now().Add(-time.Minute))

	assertErrorIs(t, repo.ResetForReplay(ctx, created.ID), models.ErrConflict)

	rawUpdateEvent(t, database, created.ID, bson.M{
		"status":       string(eventmodels.OutboxStatusDead),
		"attempts":     eventmodels.MaxAttempts,
		"last_error":   "boom",
		"replay_count": 0,
	})
	if err := repo.ResetForReplay(ctx, created.ID); err != nil {
		t.Fatalf("ResetForReplay: %v", err)
	}
	stored, err := repo.Event(ctx, created.ID)
	if err != nil {
		t.Fatalf("Event: %v", err)
	}
	if stored.Status != eventmodels.OutboxStatusPending || stored.Attempts != 0 || stored.ReplayCount != 1 {
		t.Errorf("after replay reset: (%q, attempts %d, replays %d), want PENDING/0/1", stored.Status, stored.Attempts, stored.ReplayCount)
	}
	if err := stored.Validate(); err != nil {
		t.Errorf("Validate() = %v, want nil", err)
	}
}

func TestListDeadFiltersSortsAndPaginates(t *testing.T) {
	repo, database := newRepository(t)
	ctx := support.TestContext(t)
	base := time.Now().Add(-10 * time.Minute)

	oldest := insertEvent(t, repo, "post-dead-list", base)
	pending := insertEvent(t, repo, "post-dead-list", base.Add(time.Minute))
	middle := insertEvent(t, repo, "post-dead-list", base.Add(2*time.Minute))
	newest := insertEvent(t, repo, "post-dead-list", base.Add(3*time.Minute))

	for _, event := range []eventmodels.OutboxEvent{oldest, middle, newest} {
		rawUpdateEvent(t, database, event.ID, bson.M{
			"status":     string(eventmodels.OutboxStatusDead),
			"attempts":   eventmodels.MaxAttempts,
			"last_error": "boom",
		})
	}

	page, err := repo.ListDead(ctx, eventsrepo.DeadInput{Offset: 0, Limit: 2})
	if err != nil {
		t.Fatalf("ListDead: %v", err)
	}
	if page.Total != 3 || page.Offset != 0 || page.Limit != 2 {
		t.Fatalf("page = %+v, want total 3 offset 0 limit 2", page)
	}
	if len(page.Events) != 2 || page.Events[0].ID != oldest.ID || page.Events[1].ID != middle.ID {
		t.Fatalf("ListDead(first page) = %v, want [oldest middle] (pending %s excluded)", page.Events, pending.ID)
	}
	for _, event := range page.Events {
		if event.Status != eventmodels.OutboxStatusDead {
			t.Errorf("listed event status = %q, want DEAD", event.Status)
		}
	}

	page, err = repo.ListDead(ctx, eventsrepo.DeadInput{Offset: 2, Limit: 2})
	if err != nil {
		t.Fatalf("ListDead(second page): %v", err)
	}
	if len(page.Events) != 1 || page.Events[0].ID != newest.ID {
		t.Fatalf("ListDead(second page) = %v, want [newest]", page.Events)
	}

	page, err = repo.ListDead(ctx, eventsrepo.DeadInput{Offset: 10, Limit: 5})
	if err != nil {
		t.Fatalf("ListDead(past end): %v", err)
	}
	if page.Total != 3 || len(page.Events) != 0 {
		t.Fatalf("ListDead(past end) = %+v, want total 3 and no events", page)
	}

	page, err = repo.ListDead(ctx, eventsrepo.DeadInput{})
	if err != nil {
		t.Fatalf("ListDead(defaults): %v", err)
	}
	if page.Offset != 0 || page.Limit != eventsrepo.DefaultDeadLimit || len(page.Events) != 3 {
		t.Fatalf("ListDead(defaults) = offset %d limit %d events %d, want 0/%d/3",
			page.Offset, page.Limit, len(page.Events), eventsrepo.DefaultDeadLimit)
	}

	page, err = repo.ListDead(ctx, eventsrepo.DeadInput{Offset: -5, Limit: eventsrepo.MaxDeadLimit + 100})
	if err != nil {
		t.Fatalf("ListDead(clamped): %v", err)
	}
	if page.Offset != 0 || page.Limit != eventsrepo.MaxDeadLimit || len(page.Events) != 3 {
		t.Fatalf("ListDead(clamped) = offset %d limit %d events %d, want 0/%d/3",
			page.Offset, page.Limit, len(page.Events), eventsrepo.MaxDeadLimit)
	}
}

func TestClaimValidation(t *testing.T) {
	repo, _ := newRepository(t)
	ctx := support.TestContext(t)

	if _, err := repo.Claim(ctx, eventsrepo.ClaimInput{Lease: time.Minute}); err == nil {
		t.Error("Claim(empty claimedBy) err = nil, want a validation refusal")
	}
	if _, err := repo.Claim(ctx, eventsrepo.ClaimInput{ClaimedBy: "relay-1"}); err == nil {
		t.Error("Claim(zero lease) err = nil, want a validation refusal")
	}
}

func TestAppendFillsDefaultsAndRejectsInvalidEvents(t *testing.T) {
	repo, _ := newRepository(t)
	ctx := support.TestContext(t)
	now := time.Now().Add(-time.Minute)

	seq, err := repo.NextSeq(ctx, "post-defaults")
	if err != nil {
		t.Fatalf("NextSeq: %v", err)
	}
	event, err := eventmodels.NewPostEvent(eventmodels.EventTypePostCreated, samplePost("post-defaults", now), uuid.NewString(), seq, now)
	if err != nil {
		t.Fatalf("NewPostEvent: %v", err)
	}
	event.ID = ""
	event.CreatedAt = time.Time{}
	event.NextAttemptAt = time.Time{}
	stored, err := repo.Append(ctx, event)
	if err != nil {
		t.Fatalf("Append: %v", err)
	}
	if stored.ID == "" || stored.CreatedAt.IsZero() || stored.NextAttemptAt.IsZero() {
		t.Errorf("Append defaults = (id %q, created %v, next %v), want all filled", stored.ID, stored.CreatedAt, stored.NextAttemptAt)
	}

	invalid, err := eventmodels.NewPostEvent(eventmodels.EventTypePostCreated, samplePost("post-defaults", now), uuid.NewString(), seq, now)
	if err != nil {
		t.Fatalf("NewPostEvent: %v", err)
	}
	invalid.Seq = 0
	if _, err := repo.Append(ctx, invalid); err == nil {
		t.Error("Append(zero seq) err = nil, want the validation refusal")
	}
}

func TestNextSeqRejectsEmptyAggregate(t *testing.T) {
	repo, _ := newRepository(t)
	if _, err := repo.NextSeq(support.TestContext(t), "  "); err == nil {
		t.Error("NextSeq(blank aggregate) err = nil, want a validation refusal")
	}
}

func TestClaimNormalizesLimitBounds(t *testing.T) {
	repo, _ := newRepository(t)
	ctx := support.TestContext(t)
	at := time.Now().Add(-time.Minute)
	insertEvent(t, repo, "post-limit-a", at)
	insertEvent(t, repo, "post-limit-b", at)

	claimed, err := repo.Claim(ctx, eventsrepo.ClaimInput{ClaimedBy: "relay-1", Lease: time.Minute, Limit: 0})
	if err != nil {
		t.Fatalf("Claim(zero limit): %v", err)
	}
	if len(claimed) != 2 {
		t.Fatalf("Claim(zero limit) claimed %d events, want both pending events", len(claimed))
	}

	insertEvent(t, repo, "post-limit-c", at)
	claimed, err = repo.Claim(ctx, eventsrepo.ClaimInput{ClaimedBy: "relay-1", Lease: time.Minute, Limit: eventsrepo.MaxClaimLimit + 100})
	if err != nil {
		t.Fatalf("Claim(oversized limit): %v", err)
	}
	if len(claimed) != 1 {
		t.Fatalf("Claim(oversized limit) claimed %d events, want the one pending event", len(claimed))
	}
}

func TestUnknownOutboxEventReportsNotFound(t *testing.T) {
	repo, _ := newRepository(t)
	ctx := support.TestContext(t)

	if _, err := repo.Event(ctx, "missing-event"); !errors.Is(err, models.ErrNotFound) {
		t.Errorf("Event(missing) err = %v, want ErrNotFound", err)
	}
	if err := repo.MarkPublished(ctx, "missing-event", "relay-1"); !errors.Is(err, models.ErrConflict) {
		t.Errorf("MarkPublished(missing) err = %v, want the stale-claim conflict", err)
	}
	if err := repo.MarkFailed(ctx, "missing-event", "relay-1", errors.New("boom")); err == nil {
		t.Error("MarkFailed(missing) err = nil, want a failure")
	}
	if err := repo.ResetForReplay(ctx, "missing-event"); !errors.Is(err, models.ErrNotFound) {
		t.Errorf("ResetForReplay(missing) err = %v, want ErrNotFound", err)
	}
}

func TestCancelledContextSurfacesWrapErrors(t *testing.T) {
	repo, database := newRepository(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	event, err := eventmodels.NewPostEvent(eventmodels.EventTypePostCreated, samplePost("post-cancelled", time.Now()), uuid.NewString(), 1, time.Now())
	if err != nil {
		t.Fatalf("NewPostEvent: %v", err)
	}
	if _, err := repo.Append(ctx, event); err == nil {
		t.Error("Append with a cancelled context = nil error, want a failure")
	}
	if _, err := repo.NextSeq(ctx, "post-cancelled"); err == nil {
		t.Error("NextSeq with a cancelled context = nil error, want a failure")
	}
	if _, err := repo.Claim(ctx, eventsrepo.ClaimInput{ClaimedBy: "relay-1", Lease: time.Minute, Limit: 1}); err == nil {
		t.Error("Claim with a cancelled context = nil error, want a failure")
	}
	if _, err := repository.New(ctx, support.ConnectMongo(t, database).Database(), observability.NullTelemetry{}); err == nil {
		t.Error("repository.New with a cancelled context = nil error, want a failure")
	}
}
