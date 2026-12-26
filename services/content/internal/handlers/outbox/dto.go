package outbox

import (
	"time"

	eventmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/events"
)

type claimRequest struct {
	ClaimedBy    string `json:"claimed_by"`
	LeaseSeconds int    `json:"lease_seconds"`
	Limit        int    `json:"limit"`
}

type markRequest struct {
	ClaimedBy string `json:"claimed_by"`
	Error     string `json:"error"`
}

type claimResponse struct {
	Events []eventResponse `json:"events"`
}

type deadResponse struct {
	Events []eventResponse `json:"events"`
	Total  int64           `json:"total"`
	Offset int             `json:"offset"`
	Limit  int             `json:"limit"`
}

type eventResponse struct {
	ID             string     `json:"id"`
	Type           string     `json:"type"`
	Topic          string     `json:"topic"`
	Key            string     `json:"key"`
	AggregateID    string     `json:"aggregate_id"`
	Seq            int64      `json:"seq"`
	Payload        string     `json:"payload,omitempty"`
	Status         string     `json:"status"`
	Attempts       int        `json:"attempts"`
	ReplayCount    int        `json:"replay_count"`
	NextAttemptAt  time.Time  `json:"next_attempt_at"`
	ClaimedBy      string     `json:"claimed_by,omitempty"`
	LeaseExpiresAt *time.Time `json:"lease_expires_at,omitempty"`
	LastError      string     `json:"last_error,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	PublishedAt    *time.Time `json:"published_at,omitempty"`
}

func eventFromModel(event eventmodels.OutboxEvent) eventResponse {
	return eventResponse{
		ID:             event.ID,
		Type:           string(event.Type),
		Topic:          event.Topic,
		Key:            event.Key,
		AggregateID:    event.AggregateID,
		Seq:            event.Seq,
		Payload:        event.PayloadJSON,
		Status:         string(event.Status),
		Attempts:       event.Attempts,
		ReplayCount:    event.ReplayCount,
		NextAttemptAt:  event.NextAttemptAt,
		ClaimedBy:      event.ClaimedBy,
		LeaseExpiresAt: event.LeaseExpiresAt,
		LastError:      event.LastError,
		CreatedAt:      event.CreatedAt,
		PublishedAt:    event.PublishedAt,
	}
}
