package models_test

import (
	"strings"
	"testing"

	eventmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/events"
	interactionmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/interactions"
)

func TestNewPostEvent(t *testing.T) {
	event := validPostEvent(t)

	if event.ID != "event-1" || event.Type != eventmodels.EventTypePostCreated {
		t.Errorf("event identity = (%q, %q), want (event-1, post.created)", event.ID, event.Type)
	}
	if event.Topic != eventmodels.TopicPosts || event.Key != "post-1" || event.AggregateID != "post-1" {
		t.Errorf("routing = (%q, %q, %q), want (posts, post-1, post-1)", event.Topic, event.Key, event.AggregateID)
	}
	if event.Seq != 1 || event.Status != eventmodels.OutboxStatusPending || event.Attempts != 0 {
		t.Errorf("lifecycle = (seq %d, %q, attempts %d), want (1, PENDING, 0)", event.Seq, event.Status, event.Attempts)
	}
	if !event.CreatedAt.Equal(testNow) || !event.NextAttemptAt.Equal(testNow) {
		t.Errorf("times = (%v, %v), want both %v", event.CreatedAt, event.NextAttemptAt, testNow)
	}
	if event.PayloadJSON != "" {
		t.Errorf("payload = %q, want empty", event.PayloadJSON)
	}
}

func TestNewPostEventRejectsWrongType(t *testing.T) {
	_, err := eventmodels.NewPostEvent(eventmodels.EventTypeUserInteracted, "post-1", "event-1", 1, testNow)
	if err == nil || !strings.Contains(err.Error(), "NewPostEvent requires a post event type") {
		t.Errorf("NewPostEvent(user.interacted) err = %v, want a type refusal", err)
	}
}

func TestNewPostEventRejectsEmptyPostID(t *testing.T) {
	_, err := eventmodels.NewPostEvent(eventmodels.EventTypePostCreated, "", "event-1", 1, testNow)
	if err == nil || !strings.Contains(err.Error(), "aggregate_id must not be empty") {
		t.Errorf("NewPostEvent(empty post id) err = %v, want an aggregate refusal", err)
	}
}

func TestNewPostEventDeleted(t *testing.T) {
	event := validDeletedEvent(t)

	if event.Type != eventmodels.EventTypePostDeleted || event.Topic != eventmodels.TopicPosts {
		t.Errorf("event = (%q, %q), want (post.deleted, posts)", event.Type, event.Topic)
	}
	if event.Key != "post-1" || event.AggregateID != "post-1" || event.Seq != 2 {
		t.Errorf("routing/seq = (%q, %q, %d), want (post-1, post-1, 2)", event.Key, event.AggregateID, event.Seq)
	}
	if event.PayloadJSON != "" {
		t.Errorf("tombstone payload = %q, want empty", event.PayloadJSON)
	}
	if err := event.Validate(); err != nil {
		t.Errorf("Validate() = %v, want nil", err)
	}
}

func TestNewUserInteractedEvent(t *testing.T) {
	event := validInteractedEvent(t)

	if event.Type != eventmodels.EventTypeUserInteracted || event.Topic != eventmodels.TopicUserInteracted {
		t.Errorf("event = (%q, %q), want (user.interacted, user-interacted)", event.Type, event.Topic)
	}
	if event.Key != "user-1" || event.AggregateID != "user-1" || event.Seq != 7 {
		t.Errorf("routing/seq = (%q, %q, %d), want (user-1, user-1, 7)", event.Key, event.AggregateID, event.Seq)
	}
	wantPayload := `{"userId":"user-1","postId":"post-1","kind":"like"}`
	if event.PayloadJSON != wantPayload {
		t.Errorf("payload = %s, want %s", event.PayloadJSON, wantPayload)
	}
}

func TestNewUserInteractedEventRejectsBadInteraction(t *testing.T) {
	_, err := eventmodels.NewUserInteractedEvent(interactionmodels.PostInteraction{
		UserID: "user-1",
		PostID: "post-1",
		Kind:   "bogus",
	}, "event-1", 1, testNow)
	if err == nil || !strings.Contains(err.Error(), "kind must be a known interaction kind") {
		t.Errorf("NewUserInteractedEvent(bogus kind) err = %v, want a kind refusal", err)
	}
}
