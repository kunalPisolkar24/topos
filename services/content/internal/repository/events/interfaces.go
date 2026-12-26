package events

import (
	"context"

	eventmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/events"
)

type EventRepository interface {
	Append(ctx context.Context, event eventmodels.OutboxEvent) (eventmodels.OutboxEvent, error)
	NextSeq(ctx context.Context, aggregateID string) (int64, error)
	Event(ctx context.Context, id string) (eventmodels.OutboxEvent, error)
	Claim(ctx context.Context, in ClaimInput) ([]eventmodels.OutboxEvent, error)
	MarkPublished(ctx context.Context, id, claimedBy string) error
	MarkFailed(ctx context.Context, id, claimedBy string, cause error) error
	ResetForReplay(ctx context.Context, id string) error
	ListDead(ctx context.Context, in DeadInput) (DeadPage, error)
}
