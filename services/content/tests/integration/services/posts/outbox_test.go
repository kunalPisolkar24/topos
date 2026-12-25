package posts_test

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	eventmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/events"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/db"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/content/internal/repository"
	interactionservice "github.com/kunalPisolkar24/topos/services/content/internal/services/interactions"
	postservice "github.com/kunalPisolkar24/topos/services/content/internal/services/posts"
	"github.com/kunalPisolkar24/topos/services/content/tests/integration/support"
)

func TestMain(m *testing.M) {
	support.Main(m)
}

// newStack wires the real repositories and services over one fresh
// database — the same composition boot builds, minus the cache
// decorator, so outbox rows are asserted against Mongo directly.
func newStack(t *testing.T) (*repository.Mongo, *db.Client, string) {
	t.Helper()
	database := "content_db_test_" + uuid.NewString()[:8]
	dbClient := support.ConnectMongo(t, database)
	repo, err := repository.New(support.TestContext(t), dbClient.Database(), observability.NullTelemetry{})
	if err != nil {
		t.Fatalf("New repository: %v", err)
	}
	return repo, dbClient, database
}

func listEvents(t *testing.T, dbClient *db.Client, aggregateID string) []eventmodels.OutboxEvent {
	t.Helper()
	ctx := support.TestContext(t)
	cursor, err := dbClient.Database().Collection("outbox_events").Find(ctx,
		bson.M{"aggregate_id": aggregateID},
		options.Find().SetSort(bson.D{{Key: "seq", Value: 1}}))
	if err != nil {
		t.Fatalf("list outbox events: %v", err)
	}
	defer cursor.Close(ctx)
	var events []eventmodels.OutboxEvent
	if err := cursor.All(ctx, &events); err != nil {
		t.Fatalf("decode outbox events: %v", err)
	}
	return events
}

func decodePostPayload(t *testing.T, event eventmodels.OutboxEvent) eventmodels.PostEventPayload {
	t.Helper()
	var payload eventmodels.PostEventPayload
	if err := json.Unmarshal([]byte(event.PayloadJSON), &payload); err != nil {
		t.Fatalf("decode payload %q: %v", event.PayloadJSON, err)
	}
	return payload
}

func TestPostWritesAppendOutboxEvents(t *testing.T) {
	repo, dbClient, _ := newStack(t)
	ctx := support.TestContext(t)
	service := postservice.NewPostService(postservice.PostDependencies{
		Posts: repo, Tags: repo, Events: repo, Tx: dbClient,
	})

	created, err := service.CreatePost(ctx, "author-1", postservice.CreatePostInput{
		Title: "Hello Outbox", Body: "body text", Tags: []string{"golang"},
	})
	if err != nil {
		t.Fatalf("CreatePost: %v", err)
	}
	events := listEvents(t, dbClient, created.ID)
	if len(events) != 1 || events[0].Type != eventmodels.EventTypePostCreated ||
		events[0].Seq != 1 || events[0].Status != eventmodels.OutboxStatusPending {
		t.Fatalf("after create: events = %+v, want one pending post.created seq 1", events)
	}
	if payload := decodePostPayload(t, events[0]); payload.PostID != created.ID || payload.Title != "Hello Outbox" {
		t.Fatalf("created payload = %+v, want the post snapshot", payload)
	}

	title := "Hello Outbox Updated"
	updated, err := service.UpdatePost(ctx, "author-1", created.ID, postservice.UpdatePostInput{Title: &title})
	if err != nil {
		t.Fatalf("UpdatePost: %v", err)
	}
	events = listEvents(t, dbClient, created.ID)
	if len(events) != 2 || events[1].Type != eventmodels.EventTypePostUpdated || events[1].Seq != 2 ||
		decodePostPayload(t, events[1]).Title != "Hello Outbox Updated" {
		t.Fatalf("after update: events = %+v, want post.updated seq 2 with the new title", events)
	}

	applied, err := service.SetSummary(ctx, created.ID, postservice.SetSummaryInput{
		Summary: "A handy summary.", BaseUpdatedAt: updated.UpdatedAt,
	})
	if err != nil || !applied {
		t.Fatalf("SetSummary = (%v, %v), want (true, nil)", applied, err)
	}
	events = listEvents(t, dbClient, created.ID)
	if len(events) != 3 || events[2].Type != eventmodels.EventTypePostUpdated || events[2].Seq != 3 ||
		decodePostPayload(t, events[2]).Summary != "A handy summary." {
		t.Fatalf("after summary: events = %+v, want post.updated seq 3 carrying the summary", events)
	}

	applied, err = service.SetSummary(ctx, created.ID, postservice.SetSummaryInput{
		Summary: "A handy summary.", BaseUpdatedAt: updated.UpdatedAt,
	})
	if err != nil || applied {
		t.Fatalf("SetSummary redelivery = (%v, %v), want (false, nil)", applied, err)
	}
	if events = listEvents(t, dbClient, created.ID); len(events) != 3 {
		t.Fatalf("after redelivery: %d events, want still 3 (no event on a no-op)", len(events))
	}

	if err := service.DeletePost(ctx, "author-1", created.ID); err != nil {
		t.Fatalf("DeletePost: %v", err)
	}
	events = listEvents(t, dbClient, created.ID)
	if len(events) != 4 || events[3].Type != eventmodels.EventTypePostDeleted || events[3].Seq != 4 ||
		events[3].PayloadJSON != "" || events[3].Topic != eventmodels.TopicPosts {
		t.Fatalf("after delete: events = %+v, want empty post.deleted tombstone seq 4", events)
	}
}

func TestInteractionWritesAppendOutboxEvents(t *testing.T) {
	repo, dbClient, _ := newStack(t)
	ctx := support.TestContext(t)
	service := interactionservice.NewInteractionService(interactionservice.InteractionDependencies{
		Interactions: repo, Events: repo, Tx: dbClient,
	})

	decode := func(event eventmodels.OutboxEvent) eventmodels.UserInteractedPayload {
		var payload eventmodels.UserInteractedPayload
		if err := json.Unmarshal([]byte(event.PayloadJSON), &payload); err != nil {
			t.Fatalf("decode payload %q: %v", event.PayloadJSON, err)
		}
		return payload
	}
	eventsFor := func() []eventmodels.OutboxEvent { return listEvents(t, dbClient, "user-1") }

	if err := service.RecordView(ctx, "user-1", "post-1"); err != nil {
		t.Fatalf("RecordView: %v", err)
	}
	events := eventsFor()
	if len(events) != 1 || events[0].Type != eventmodels.EventTypeUserInteracted || events[0].Seq != 1 ||
		decode(events[0]).Kind != "view" {
		t.Fatalf("after first view: events = %+v, want user.interacted view seq 1", events)
	}

	if err := service.RecordView(ctx, "user-1", "post-1"); err != nil {
		t.Fatalf("RecordView repeat: %v", err)
	}
	if events = eventsFor(); len(events) != 1 {
		t.Fatalf("after repeat view: %d events, want still 1", len(events))
	}

	on, err := service.ToggleLike(ctx, "user-1", "post-1")
	if err != nil || !on {
		t.Fatalf("ToggleLike on = (%v, %v), want (true, nil)", on, err)
	}
	events = eventsFor()
	if len(events) != 2 || events[1].Seq != 2 || decode(events[1]).Kind != "like" {
		t.Fatalf("after like: events = %+v, want user.interacted like seq 2 alongside the view", events)
	}

	on, err = service.ToggleLike(ctx, "user-1", "post-1")
	if err != nil || on {
		t.Fatalf("ToggleLike off = (%v, %v), want (false, nil)", on, err)
	}
	if events = eventsFor(); len(events) != 2 {
		t.Fatalf("after unlike: %d events, want still 2 (no event on toggle-off)", len(events))
	}

	on, err = service.ToggleLike(ctx, "user-1", "post-1")
	if err != nil || !on {
		t.Fatalf("ToggleLike on again = (%v, %v), want (true, nil)", on, err)
	}
	events = eventsFor()
	if len(events) != 3 || events[2].Seq != 3 || decode(events[2]).Kind != "like" {
		t.Fatalf("after re-like: events = %+v, want a fresh like event seq 3", events)
	}
}
