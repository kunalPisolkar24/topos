package events

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	interactionmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/interactions"
	postmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/posts"
)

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

type UserInteractedPayload struct {
	UserID string                 `json:"userId"`
	PostID string                 `json:"postId"`
	Kind   interactionmodels.Kind `json:"kind"`
}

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

type OutboxCounter struct {
	ID  string `bson:"_id"`
	Seq int64  `bson:"seq"`
}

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
