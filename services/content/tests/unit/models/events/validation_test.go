package models_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	eventmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/events"
	interactionmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/interactions"
	postmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/posts"
)

var testNow = time.Date(2026, 12, 24, 10, 15, 30, 123000000, time.UTC)

func strPtr(value string) *string {
	return &value
}

func samplePost() postmodels.Post {
	return postmodels.Post{
		ID:            "post-1",
		Title:         "Hello",
		Body:          "Body text",
		ImageURL:      strPtr("https://example.com/cover.png"),
		Tags:          []string{"go"},
		Summary:       "Sum",
		SummaryStatus: postmodels.SummaryStatusCompleted,
		CreatedAt:     testNow,
		UpdatedAt:     testNow,
	}
}

func validPostEvent(t *testing.T) eventmodels.OutboxEvent {
	t.Helper()
	event, err := eventmodels.NewPostEvent(eventmodels.EventTypePostCreated, samplePost(), "event-1", 1, testNow)
	if err != nil {
		t.Fatalf("NewPostEvent() err = %v, want nil", err)
	}
	return event
}

func validDeletedEvent(t *testing.T) eventmodels.OutboxEvent {
	t.Helper()
	event, err := eventmodels.NewPostDeletedEvent("post-1", "event-2", 2, testNow)
	if err != nil {
		t.Fatalf("NewPostDeletedEvent() err = %v, want nil", err)
	}
	return event
}

func validInteractedEvent(t *testing.T) eventmodels.OutboxEvent {
	t.Helper()
	event, err := eventmodels.NewUserInteractedEvent(interactionmodels.PostInteraction{
		ID:     "interaction-1",
		UserID: "user-1",
		PostID: "post-1",
		Kind:   interactionmodels.KindLike,
	}, "event-3", 7, testNow)
	if err != nil {
		t.Fatalf("NewUserInteractedEvent() err = %v, want nil", err)
	}
	return event
}

func TestEventTypeValid(t *testing.T) {
	for eventType, want := range map[eventmodels.EventType]bool{
		eventmodels.EventTypePostCreated:    true,
		eventmodels.EventTypePostUpdated:    true,
		eventmodels.EventTypePostDeleted:    true,
		eventmodels.EventTypeUserInteracted: true,
		"":                                  false,
		"post_created":                      false,
		"POST.CREATED":                      false,
	} {
		if got := eventType.Valid(); got != want {
			t.Errorf("EventType(%q).Valid() = %v, want %v", eventType, got, want)
		}
	}
}

func TestOutboxStatusValid(t *testing.T) {
	for status, want := range map[eventmodels.OutboxStatus]bool{
		eventmodels.OutboxStatusPending:   true,
		eventmodels.OutboxStatusClaimed:   true,
		eventmodels.OutboxStatusPublished: true,
		eventmodels.OutboxStatusDead:      true,
		"":                                false,
		"pending":                         false,
		"FAILED":                          false,
	} {
		if got := status.Valid(); got != want {
			t.Errorf("OutboxStatus(%q).Valid() = %v, want %v", status, got, want)
		}
	}
}

func TestOutboxEventValidate(t *testing.T) {
	for name, tc := range map[string]struct {
		mutate  func(t *testing.T, e *eventmodels.OutboxEvent)
		wantErr string
	}{
		"a well-formed post event serves": {},
		"a well-formed tombstone serves": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			*e = validDeletedEvent(t)
		}},
		"a well-formed interaction event serves": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			*e = validInteractedEvent(t)
		}},
		"a published post event serves": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			e.Status = eventmodels.OutboxStatusPublished
			publishedAt := testNow
			e.PublishedAt = &publishedAt
		}},
		"a claimed post event serves": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			e.Status = eventmodels.OutboxStatusClaimed
			e.ClaimedBy = "relay-1"
			lease := testNow.Add(time.Minute)
			e.LeaseExpiresAt = &lease
		}},
		"a dead post event serves": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			e.Status = eventmodels.OutboxStatusDead
			e.Attempts = eventmodels.MaxAttempts
			e.LastError = "broker unavailable"
		}},
		"an unknown type fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			e.Type = "post.moved"
		}, wantErr: "type must be a known event type"},
		"an unknown status fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			e.Status = "FAILED"
		}, wantErr: "status must be a known outbox status"},
		"an empty id fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			e.ID = "  "
		}, wantErr: "id must not be empty"},
		"a zero sequence fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			e.Seq = 0
		}, wantErr: "seq must be positive"},
		"a negative attempt count fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			e.Attempts = -1
		}, wantErr: "attempts must not be negative"},
		"an attempt count over the cap fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			e.Attempts = eventmodels.MaxAttempts + 1
		}, wantErr: "attempts must not exceed"},
		"a negative replay count fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			e.ReplayCount = -1
		}, wantErr: "replay_count must not be negative"},
		"a zero created_at fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			e.CreatedAt = time.Time{}
		}, wantErr: "created_at must not be zero"},
		"a zero next_attempt_at fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			e.NextAttemptAt = time.Time{}
		}, wantErr: "next_attempt_at must not be zero"},
		"the wrong topic for a post event fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			e.Topic = eventmodels.TopicUserInteracted
		}, wantErr: "topic must be"},
		"a key apart from the aggregate fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			e.Key = "post-2"
		}, wantErr: "key must equal aggregate_id"},
		"an empty aggregate fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			e.AggregateID = "  "
		}, wantErr: "aggregate_id must not be empty"},
		"an empty payload on a post event fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			e.PayloadJSON = ""
		}, wantErr: "payload must not be empty"},
		"a malformed payload fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			e.PayloadJSON = "{nope"
		}, wantErr: "payload must be a post event payload"},
		"a payload for another post fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			e.PayloadJSON = `{"postId":"post-2","eventType":"post.created","title":"Hello","body":"Body text","createdAt":"2026-12-24T10:15:30.123Z","updatedAt":"2026-12-24T10:15:30.123Z"}`
		}, wantErr: "payload postId must equal aggregate_id"},
		"a payload of another type fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			e.PayloadJSON = `{"postId":"post-1","eventType":"post.updated","title":"Hello","body":"Body text","createdAt":"2026-12-24T10:15:30.123Z","updatedAt":"2026-12-24T10:15:30.123Z"}`
		}, wantErr: "payload eventType must equal"},
		"a payload without a title fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			e.PayloadJSON = `{"postId":"post-1","eventType":"post.created","title":"","body":"Body text","createdAt":"2026-12-24T10:15:30.123Z","updatedAt":"2026-12-24T10:15:30.123Z"}`
		}, wantErr: "payload title must not be empty"},
		"a tombstone carrying a payload fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			*e = validDeletedEvent(t)
			e.PayloadJSON = "{}"
		}, wantErr: "payload must be empty for the post.deleted tombstone"},
		"an interaction payload for another user fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			*e = validInteractedEvent(t)
			e.PayloadJSON = `{"userId":"user-2","postId":"post-1","kind":"like"}`
		}, wantErr: "payload userId must equal aggregate_id"},
		"an interaction payload with an unknown kind fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			*e = validInteractedEvent(t)
			e.PayloadJSON = `{"userId":"user-1","postId":"post-1","kind":"bogus"}`
		}, wantErr: "payload kind must be a known interaction kind"},
		"a published event without published_at fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			e.Status = eventmodels.OutboxStatusPublished
		}, wantErr: "published_at must be set while PUBLISHED"},
		"a pending event with published_at fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			publishedAt := testNow
			e.PublishedAt = &publishedAt
		}, wantErr: "published_at must be unset while PENDING"},
		"a claimed event without a claimer fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			e.Status = eventmodels.OutboxStatusClaimed
			lease := testNow.Add(time.Minute)
			e.LeaseExpiresAt = &lease
		}, wantErr: "claimed_by must not be empty while CLAIMED"},
		"a claimed event without a lease fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			e.Status = eventmodels.OutboxStatusClaimed
			e.ClaimedBy = "relay-1"
		}, wantErr: "lease_expires_at must be set while CLAIMED"},
		"a dead event under the attempt cap fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			e.Status = eventmodels.OutboxStatusDead
			e.Attempts = 3
			e.LastError = "boom"
		}, wantErr: "attempts must have reached"},
		"a dead event without an error fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			e.Status = eventmodels.OutboxStatusDead
			e.Attempts = eventmodels.MaxAttempts
		}, wantErr: "last_error must not be empty while DEAD"},
		"a payload without a body fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			e.PayloadJSON = `{"postId":"post-1","eventType":"post.created","title":"Hello","body":"","createdAt":"2026-12-24T10:15:30.123Z","updatedAt":"2026-12-24T10:15:30.123Z"}`
		}, wantErr: "payload body must not be empty"},
		"a payload without timestamps fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			e.PayloadJSON = `{"postId":"post-1","eventType":"post.created","title":"Hello","body":"Body text"}`
		}, wantErr: "payload createdAt and updatedAt must not be zero"},
		"a tombstone on the wrong topic fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			*e = validDeletedEvent(t)
			e.Topic = eventmodels.TopicUserInteracted
		}, wantErr: "topic must be"},
		"an interaction event on the wrong topic fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			*e = validInteractedEvent(t)
			e.Topic = eventmodels.TopicPosts
		}, wantErr: "topic must be"},
		"an interaction event with an empty payload fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			*e = validInteractedEvent(t)
			e.PayloadJSON = ""
		}, wantErr: "payload must not be empty"},
		"an interaction event with a malformed payload fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			*e = validInteractedEvent(t)
			e.PayloadJSON = "{nope"
		}, wantErr: "payload must be a user.interacted payload"},
		"an interaction payload without a post fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			*e = validInteractedEvent(t)
			e.PayloadJSON = `{"userId":"user-1","postId":"","kind":"like"}`
		}, wantErr: "payload postId must not be empty"},
		"a claimed event with published_at fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			e.Status = eventmodels.OutboxStatusClaimed
			e.ClaimedBy = "relay-1"
			lease := testNow.Add(time.Minute)
			e.LeaseExpiresAt = &lease
			publishedAt := testNow
			e.PublishedAt = &publishedAt
		}, wantErr: "published_at must be unset while CLAIMED"},
		"a dead event with published_at fails": {mutate: func(t *testing.T, e *eventmodels.OutboxEvent) {
			e.Status = eventmodels.OutboxStatusDead
			e.Attempts = eventmodels.MaxAttempts
			e.LastError = "boom"
			publishedAt := testNow
			e.PublishedAt = &publishedAt
		}, wantErr: "published_at must be unset while DEAD"},
	} {
		t.Run(name, func(t *testing.T) {
			event := validPostEvent(t)
			if tc.mutate != nil {
				tc.mutate(t, &event)
			}
			err := event.Validate()
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate() = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("Validate() = %v, want it to contain %q", err, tc.wantErr)
			}
		})
	}
}

func TestValidationErrorFieldReason(t *testing.T) {
	event := validPostEvent(t)
	event.Type = "post.moved"

	var validationErr *eventmodels.ValidationError
	if !errors.As(event.Validate(), &validationErr) {
		t.Fatal("Validate() error is not a *ValidationError")
	}
	field, reason := validationErr.FieldReason()
	if field != "type" || !strings.Contains(reason, "post.moved") {
		t.Errorf("FieldReason() = (%q, %q), want the type refusal", field, reason)
	}
}
