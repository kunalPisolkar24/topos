package events

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Validate checks the stored shape of an event: a known type and
// status, routing consistent with the type, a payload matching the
// type, and the invariants each status implies. Claimability and
// transitions are methods, not checked here beyond their stored fields.
func (e OutboxEvent) Validate() error {
	if !e.Type.Valid() {
		return newValidationError("type", fmt.Sprintf("must be a known event type; got %q", e.Type))
	}
	if !e.Status.Valid() {
		return newValidationError("status", fmt.Sprintf("must be a known outbox status; got %q", e.Status))
	}
	if strings.TrimSpace(e.ID) == "" {
		return newValidationError("id", "must not be empty")
	}
	if e.Seq <= 0 {
		return newValidationError("seq", "must be positive")
	}
	if e.Attempts < 0 {
		return newValidationError("attempts", "must not be negative")
	}
	if e.Attempts > MaxAttempts {
		return newValidationError("attempts", fmt.Sprintf("must not exceed %d", MaxAttempts))
	}
	if e.ReplayCount < 0 {
		return newValidationError("replay_count", "must not be negative")
	}
	if e.CreatedAt.IsZero() {
		return newValidationError("created_at", "must not be zero")
	}
	if e.NextAttemptAt.IsZero() {
		return newValidationError("next_attempt_at", "must not be zero")
	}
	if err := e.validateRouting(); err != nil {
		return err
	}
	return e.validateStatus()
}

func (e OutboxEvent) validateRouting() error {
	if strings.TrimSpace(e.AggregateID) == "" {
		return newValidationError("aggregate_id", "must not be empty")
	}
	if e.Key != e.AggregateID {
		return newValidationError("key", "must equal aggregate_id")
	}
	switch e.Type {
	case EventTypePostCreated, EventTypePostUpdated:
		if e.Topic != TopicPosts {
			return newValidationError("topic", fmt.Sprintf("must be %q for post events; got %q", TopicPosts, e.Topic))
		}
		return e.validatePostPayload()
	case EventTypePostDeleted:
		if e.Topic != TopicPosts {
			return newValidationError("topic", fmt.Sprintf("must be %q for post events; got %q", TopicPosts, e.Topic))
		}
		if strings.TrimSpace(e.PayloadJSON) != "" {
			return newValidationError("payload", "must be empty for the post.deleted tombstone")
		}
		return nil
	case EventTypeUserInteracted:
		if e.Topic != TopicUserInteracted {
			return newValidationError("topic", fmt.Sprintf("must be %q for user.interacted; got %q", TopicUserInteracted, e.Topic))
		}
		return e.validateInteractedPayload()
	default:
		return newValidationError("type", fmt.Sprintf("must be a known event type; got %q", e.Type))
	}
}

func (e OutboxEvent) validatePostPayload() error {
	payload, err := decodePostPayload(e.PayloadJSON)
	if err != nil {
		return err
	}
	if payload.PostID != e.AggregateID {
		return newValidationError("payload", "postId must equal aggregate_id")
	}
	if payload.EventType != e.Type {
		return newValidationError("payload", fmt.Sprintf("eventType must equal the event type %q; got %q", e.Type, payload.EventType))
	}
	if strings.TrimSpace(payload.Title) == "" {
		return newValidationError("payload", "title must not be empty")
	}
	if strings.TrimSpace(payload.Body) == "" {
		return newValidationError("payload", "body must not be empty")
	}
	if payload.CreatedAt.IsZero() || payload.UpdatedAt.IsZero() {
		return newValidationError("payload", "createdAt and updatedAt must not be zero")
	}
	return nil
}

func (e OutboxEvent) validateInteractedPayload() error {
	payload, err := decodeUserInteractedPayload(e.PayloadJSON)
	if err != nil {
		return err
	}
	if payload.UserID != e.AggregateID {
		return newValidationError("payload", "userId must equal aggregate_id")
	}
	if strings.TrimSpace(payload.PostID) == "" {
		return newValidationError("payload", "postId must not be empty")
	}
	if !payload.Kind.Valid() {
		return newValidationError("payload", fmt.Sprintf("kind must be a known interaction kind; got %q", payload.Kind))
	}
	return nil
}

func (e OutboxEvent) validateStatus() error {
	switch e.Status {
	case OutboxStatusPending:
		if e.PublishedAt != nil {
			return newValidationError("published_at", "must be unset while PENDING")
		}
	case OutboxStatusClaimed:
		if strings.TrimSpace(e.ClaimedBy) == "" {
			return newValidationError("claimed_by", "must not be empty while CLAIMED")
		}
		if e.LeaseExpiresAt == nil {
			return newValidationError("lease_expires_at", "must be set while CLAIMED")
		}
		if e.PublishedAt != nil {
			return newValidationError("published_at", "must be unset while CLAIMED")
		}
	case OutboxStatusPublished:
		if e.PublishedAt == nil {
			return newValidationError("published_at", "must be set while PUBLISHED")
		}
	case OutboxStatusDead:
		if e.Attempts < MaxAttempts {
			return newValidationError("attempts", fmt.Sprintf("must have reached %d while DEAD", MaxAttempts))
		}
		if strings.TrimSpace(e.LastError) == "" {
			return newValidationError("last_error", "must not be empty while DEAD")
		}
		if e.PublishedAt != nil {
			return newValidationError("published_at", "must be unset while DEAD")
		}
	}
	return nil
}

func decodePostPayload(raw string) (PostEventPayload, error) {
	if strings.TrimSpace(raw) == "" {
		return PostEventPayload{}, newValidationError("payload", "must not be empty")
	}
	var payload PostEventPayload
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return PostEventPayload{}, newValidationError("payload", fmt.Sprintf("must be a post event payload: %v", err))
	}
	return payload, nil
}

func decodeUserInteractedPayload(raw string) (UserInteractedPayload, error) {
	if strings.TrimSpace(raw) == "" {
		return UserInteractedPayload{}, newValidationError("payload", "must not be empty")
	}
	var payload UserInteractedPayload
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return UserInteractedPayload{}, newValidationError("payload", fmt.Sprintf("must be a user.interacted payload: %v", err))
	}
	return payload, nil
}
