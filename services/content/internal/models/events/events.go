package events

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	interactionmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/interactions"
	postmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/posts"
)

// EventType names what happened to the aggregate an event belongs to.
type EventType string

const (
	EventTypePostCreated    EventType = "post.created"
	EventTypePostUpdated    EventType = "post.updated"
	EventTypePostDeleted    EventType = "post.deleted"
	EventTypeUserInteracted EventType = "user.interacted"
)

func (t EventType) Valid() bool {
	switch t {
	case EventTypePostCreated, EventTypePostUpdated, EventTypePostDeleted, EventTypeUserInteracted:
		return true
	default:
		return false
	}
}

// OutboxStatus is the relay lifecycle of a persisted event. PENDING is
// the initial state, set in the same transaction as the domain write.
type OutboxStatus string

const (
	OutboxStatusPending   OutboxStatus = "PENDING"
	OutboxStatusClaimed   OutboxStatus = "CLAIMED"
	OutboxStatusPublished OutboxStatus = "PUBLISHED"
	OutboxStatusDead      OutboxStatus = "DEAD"
)

func (s OutboxStatus) Valid() bool {
	switch s {
	case OutboxStatusPending, OutboxStatusClaimed, OutboxStatusPublished, OutboxStatusDead:
		return true
	default:
		return false
	}
}

// PostEventPayload is the Kafka value for post.created and
// post.updated: a self-contained snapshot taken at write time, so
// consumers never need to re-read the post. UpdatedAt rides along so a
// worker finishing old work can tell its snapshot went stale.
type PostEventPayload struct {
	PostID        string                   `json:"postId"`
	EventType     EventType                `json:"eventType"`
	Title         string                   `json:"title"`
	Body          string                   `json:"body"`
	ImageURL      *string                  `json:"imageUrl,omitempty"`
	Summary       string                   `json:"summary,omitempty"`
	SummaryStatus postmodels.SummaryStatus `json:"summaryStatus,omitempty"`
	Tags          []string                 `json:"tags,omitempty"`
	CreatedAt     time.Time                `json:"createdAt"`
	UpdatedAt     time.Time                `json:"updatedAt"`
}

// UserInteractedPayload is the Kafka value for user.interacted. Signal
// weighting is consumer policy, deliberately not carried here.
type UserInteractedPayload struct {
	UserID string                 `json:"userId"`
	PostID string                 `json:"postId"`
	Kind   interactionmodels.Kind `json:"kind"`
}

// OutboxEvent is one durable record of a domain change, written to the
// outbox collection in the same transaction as the change itself and
// published to Kafka later by the relay. PayloadJSON is the exact Kafka
// value, marshaled once at construction; it is empty only for the
// post.deleted tombstone, which publishes a key with no value.
type OutboxEvent struct {
	ID             string       `bson:"_id"`
	Type           EventType    `bson:"type"`
	Topic          string       `bson:"topic"`
	Key            string       `bson:"key"`
	AggregateID    string       `bson:"aggregate_id"`
	Seq            int64        `bson:"seq"`
	PayloadJSON    string       `bson:"payload,omitempty"`
	Status         OutboxStatus `bson:"status"`
	Attempts       int          `bson:"attempts"`
	ReplayCount    int          `bson:"replay_count"`
	NextAttemptAt  time.Time    `bson:"next_attempt_at"`
	ClaimedBy      string       `bson:"claimed_by,omitempty"`
	LeaseExpiresAt *time.Time   `bson:"lease_expires_at,omitempty"`
	LastError      string       `bson:"last_error,omitempty"`
	CreatedAt      time.Time    `bson:"created_at"`
	PublishedAt    *time.Time   `bson:"published_at,omitempty"`
}

// OutboxCounter holds the latest sequence issued for one aggregate.
// The repository increments it in the same transaction as the domain
// write, so Seq is monotonic per aggregate even when timestamps tie at
// millisecond precision.
type OutboxCounter struct {
	ID  string `bson:"_id"`
	Seq int64  `bson:"seq"`
}

// NewPostEvent builds a post.created or post.updated event from a post
// snapshot. The caller supplies the event id, the aggregate sequence
// from the counter, and the write time, keeping construction pure.
func NewPostEvent(eventType EventType, post postmodels.Post, eventID string, seq int64, now time.Time) (OutboxEvent, error) {
	if eventType != EventTypePostCreated && eventType != EventTypePostUpdated {
		return OutboxEvent{}, newValidationError("type", fmt.Sprintf("NewPostEvent requires post.created or post.updated; got %q", eventType))
	}
	payload, err := marshalPayload(PostEventPayload{
		PostID:        post.ID,
		EventType:     eventType,
		Title:         post.Title,
		Body:          post.Body,
		ImageURL:      post.ImageURL,
		Summary:       post.Summary,
		SummaryStatus: post.SummaryStatus,
		Tags:          post.Tags,
		CreatedAt:     post.CreatedAt,
		UpdatedAt:     post.UpdatedAt,
	})
	if err != nil {
		return OutboxEvent{}, err
	}
	event := OutboxEvent{
		ID:            eventID,
		Type:          eventType,
		Topic:         TopicPosts,
		Key:           post.ID,
		AggregateID:   post.ID,
		Seq:           seq,
		PayloadJSON:   payload,
		Status:        OutboxStatusPending,
		NextAttemptAt: now,
		CreatedAt:     now,
	}
	if err := event.Validate(); err != nil {
		return OutboxEvent{}, err
	}
	return event, nil
}

// NewPostDeletedEvent builds the tombstone for a deleted post: topic
// and key only, no value. It shares the post's sequence counter, so it
// always orders after the post's created/updated events.
func NewPostDeletedEvent(postID, eventID string, seq int64, now time.Time) (OutboxEvent, error) {
	event := OutboxEvent{
		ID:            eventID,
		Type:          EventTypePostDeleted,
		Topic:         TopicPosts,
		Key:           postID,
		AggregateID:   postID,
		Seq:           seq,
		Status:        OutboxStatusPending,
		NextAttemptAt: now,
		CreatedAt:     now,
	}
	if err := event.Validate(); err != nil {
		return OutboxEvent{}, err
	}
	return event, nil
}

// NewUserInteractedEvent builds a user.interacted event from a recorded
// interaction. The aggregate is the user, matching the Kafka key.
func NewUserInteractedEvent(interaction interactionmodels.PostInteraction, eventID string, seq int64, now time.Time) (OutboxEvent, error) {
	payload, err := marshalPayload(UserInteractedPayload{
		UserID: interaction.UserID,
		PostID: interaction.PostID,
		Kind:   interaction.Kind,
	})
	if err != nil {
		return OutboxEvent{}, err
	}
	event := OutboxEvent{
		ID:            eventID,
		Type:          EventTypeUserInteracted,
		Topic:         TopicUserInteracted,
		Key:           interaction.UserID,
		AggregateID:   interaction.UserID,
		Seq:           seq,
		PayloadJSON:   payload,
		Status:        OutboxStatusPending,
		NextAttemptAt: now,
		CreatedAt:     now,
	}
	if err := event.Validate(); err != nil {
		return OutboxEvent{}, err
	}
	return event, nil
}

func marshalPayload(payload any) (string, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("models: marshal event payload: %w", err)
	}
	if strings.TrimSpace(string(raw)) == "" {
		return "", newValidationError("payload", "must not be empty")
	}
	return string(raw), nil
}
