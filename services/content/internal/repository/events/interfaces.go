package events

import (
	"context"

	eventmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/events"
)

// EventRepository is the outbox data-access contract. It is shaped for
// the internal API the relay will call: claim a batch, then settle each
// event as published or failed under the claim token. Every write
// honors a Mongo session carried in ctx, so the service layer can later
// compose domain writes with NextSeq and Create in one transaction;
// this layer never starts a transaction itself. Conditional marks that
// lose their claim answer models.ErrConflict.
type EventRepository interface {
	// Append inserts a caller-built event, filling a server id and
	// timestamps when unset. A duplicate (aggregate_id, seq) pair
	// answers models.ErrConflict via the unique index. Named Append
	// rather than Create so the embedded stores' method sets stay
	// unambiguous on the repository aggregator.
	Append(ctx context.Context, event eventmodels.OutboxEvent) (eventmodels.OutboxEvent, error)
	// NextSeq atomically advances an aggregate's sequence and returns
	// the new value, starting at 1 for a fresh aggregate.
	NextSeq(ctx context.Context, aggregateID string) (int64, error)
	// Event loads one event by id.
	Event(ctx context.Context, id string) (eventmodels.OutboxEvent, error)
	// Claim atomically claims up to Limit claimable events (due
	// PENDING, or CLAIMED with a lapsed lease) under ClaimInput.Lease,
	// oldest first. Concurrent claims never return the same event.
	Claim(ctx context.Context, in ClaimInput) ([]eventmodels.OutboxEvent, error)
	// MarkPublished settles a claimed event as published, keeping the
	// document for the retention TTL instead of deleting it.
	MarkPublished(ctx context.Context, id, claimedBy string) error
	// MarkFailed records a failed publish under a claim: the event
	// reschedules with backoff, or settles DEAD at the attempt cap.
	MarkFailed(ctx context.Context, id, claimedBy string, cause error) error
	// ResetForReplay returns a DEAD event to PENDING for manual replay.
	ResetForReplay(ctx context.Context, id string) error
}
