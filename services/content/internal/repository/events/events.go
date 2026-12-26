package events

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	driver "go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	eventmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/events"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/content/internal/repository/utils"
)

func (r *EventStore) Append(ctx context.Context, event eventmodels.OutboxEvent) (eventmodels.OutboxEvent, error) {
	return utils.Recorded(r.telemetry, observability.DatastoreOperationCreateOutboxEvent, func() (eventmodels.OutboxEvent, error) {
		return r.appendEvent(ctx, event)
	})
}

func (r *EventStore) appendEvent(ctx context.Context, event eventmodels.OutboxEvent) (eventmodels.OutboxEvent, error) {
	if event.ID == "" {
		event.ID = uuid.NewString()
	}
	if event.CreatedAt.IsZero() {
		event.CreatedAt = time.Now()
	}
	event.CreatedAt = utils.Stamp(event.CreatedAt)
	if event.NextAttemptAt.IsZero() {
		event.NextAttemptAt = event.CreatedAt
	}
	event.NextAttemptAt = utils.Stamp(event.NextAttemptAt)
	if err := event.Validate(); err != nil {
		return eventmodels.OutboxEvent{}, err
	}
	if _, err := r.events.InsertOne(ctx, event); err != nil {
		if driver.IsDuplicateKeyError(err) {
			return eventmodels.OutboxEvent{}, models.ErrConflict
		}
		return eventmodels.OutboxEvent{}, utils.Wrap("create outbox event", err)
	}
	return event, nil
}

func (r *EventStore) NextSeq(ctx context.Context, aggregateID string) (int64, error) {
	return utils.Recorded(r.telemetry, observability.DatastoreOperationNextOutboxSeq, func() (int64, error) {
		return r.nextSeq(ctx, aggregateID)
	})
}

func (r *EventStore) nextSeq(ctx context.Context, aggregateID string) (int64, error) {
	if strings.TrimSpace(aggregateID) == "" {
		return 0, &eventmodels.ValidationError{Field: "aggregate_id", Reason: "must not be empty"}
	}
	var counter eventmodels.OutboxCounter
	err := r.counters.FindOneAndUpdate(ctx,
		bson.M{"_id": aggregateID},
		bson.M{"$inc": bson.M{"seq": int64(1)}},
		options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After),
	).Decode(&counter)
	if err != nil {
		return 0, utils.Wrap("next outbox seq", err)
	}
	return counter.Seq, nil
}

func (r *EventStore) Event(ctx context.Context, id string) (eventmodels.OutboxEvent, error) {
	return utils.Recorded(r.telemetry, observability.DatastoreOperationOutboxEvent, func() (eventmodels.OutboxEvent, error) {
		return r.findOne(ctx, bson.M{"_id": id})
	})
}

func (r *EventStore) ListDead(ctx context.Context, in DeadInput) (DeadPage, error) {
	return utils.Recorded(r.telemetry, observability.DatastoreOperationListDeadOutboxEvents, func() (DeadPage, error) {
		return r.listDead(ctx, in)
	})
}

func (r *EventStore) listDead(ctx context.Context, in DeadInput) (DeadPage, error) {
	in = normalizeDeadInput(in)
	filter := bson.M{"status": string(eventmodels.OutboxStatusDead)}

	total, err := r.events.CountDocuments(ctx, filter)
	if err != nil {
		return DeadPage{}, utils.Wrap("count dead outbox events", err)
	}

	cursor, err := r.events.Find(ctx, filter, options.Find().
		SetSort(bson.D{{Key: "created_at", Value: 1}, {Key: "_id", Value: 1}}).
		SetSkip(int64(in.Offset)).
		SetLimit(int64(in.Limit)))
	if err != nil {
		return DeadPage{}, utils.Wrap("list dead outbox events", err)
	}
	defer func() { _ = cursor.Close(ctx) }()

	events := make([]eventmodels.OutboxEvent, 0, in.Limit)
	if err := cursor.All(ctx, &events); err != nil {
		return DeadPage{}, utils.Wrap("list dead outbox events", err)
	}
	return DeadPage{Events: events, Total: total, Offset: in.Offset, Limit: in.Limit}, nil
}

func (r *EventStore) Claim(ctx context.Context, in ClaimInput) ([]eventmodels.OutboxEvent, error) {
	return utils.Recorded(r.telemetry, observability.DatastoreOperationClaimOutboxEvents, func() ([]eventmodels.OutboxEvent, error) {
		return r.claim(ctx, in)
	})
}

func claimableFilter(now time.Time) bson.M {
	return bson.M{"$or": bson.A{
		bson.M{"status": string(eventmodels.OutboxStatusPending), "next_attempt_at": bson.M{"$lte": now}},
		bson.M{"status": string(eventmodels.OutboxStatusClaimed), "lease_expires_at": bson.M{"$lte": now}},
	}}
}

func (r *EventStore) claim(ctx context.Context, in ClaimInput) ([]eventmodels.OutboxEvent, error) {
	if strings.TrimSpace(in.ClaimedBy) == "" {
		return nil, &eventmodels.ValidationError{Field: "claimed_by", Reason: "must not be empty"}
	}
	if in.Lease <= 0 {
		return nil, &eventmodels.ValidationError{Field: "lease", Reason: "must be positive"}
	}
	limit := normalizeClaimLimit(in.Limit)
	now := utils.Stamp(time.Now())
	leaseExpiresAt := utils.Stamp(now.Add(in.Lease))
	claimable := claimableFilter(now)

	cursor, err := r.events.Find(ctx, claimable, options.Find().
		SetSort(bson.D{{Key: "created_at", Value: 1}, {Key: "_id", Value: 1}}).
		SetLimit(int64(limit)))
	if err != nil {
		return nil, utils.Wrap("claim outbox events", err)
	}
	defer func() { _ = cursor.Close(ctx) }()
	var candidates []eventmodels.OutboxEvent
	if err := cursor.All(ctx, &candidates); err != nil {
		return nil, utils.Wrap("claim outbox events", err)
	}

	claimed := make([]eventmodels.OutboxEvent, 0, len(candidates))
	for _, candidate := range candidates {
		filter := bson.M{"_id": candidate.ID, "$or": claimable["$or"]}
		update := bson.M{"$set": bson.M{
			"status":           string(eventmodels.OutboxStatusClaimed),
			"claimed_by":       in.ClaimedBy,
			"lease_expires_at": leaseExpiresAt,
		}}
		var event eventmodels.OutboxEvent
		err := r.events.FindOneAndUpdate(ctx, filter, update,
			options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&event)
		if errors.Is(err, driver.ErrNoDocuments) {
			continue
		}
		if err != nil {
			return nil, utils.Wrap("claim outbox event", err)
		}
		claimed = append(claimed, event)
	}
	return claimed, nil
}

func (r *EventStore) MarkPublished(ctx context.Context, id, claimedBy string) error {
	_, err := utils.Recorded(r.telemetry, observability.DatastoreOperationMarkOutboxPublished, func() (struct{}, error) {
		return struct{}{}, r.markPublished(ctx, id, claimedBy)
	})
	return err
}

func (r *EventStore) markPublished(ctx context.Context, id, claimedBy string) error {
	event, err := r.ownedClaim(ctx, id, claimedBy)
	if err != nil {
		return err
	}
	now := utils.Stamp(time.Now())
	event.MarkPublished(now)
	return r.persistTransition(ctx, bson.M{
		"_id":        id,
		"claimed_by": claimedBy,
		"status":     string(eventmodels.OutboxStatusClaimed),
	}, event)
}

func (r *EventStore) MarkFailed(ctx context.Context, id, claimedBy string, cause error) error {
	_, err := utils.Recorded(r.telemetry, observability.DatastoreOperationMarkOutboxFailed, func() (struct{}, error) {
		return struct{}{}, r.markFailed(ctx, id, claimedBy, cause)
	})
	return err
}

func (r *EventStore) markFailed(ctx context.Context, id, claimedBy string, cause error) error {
	event, err := r.ownedClaim(ctx, id, claimedBy)
	if err != nil {
		return err
	}
	now := utils.Stamp(time.Now())
	event.MarkFailed(cause, now)
	return r.persistTransition(ctx, bson.M{
		"_id":        id,
		"claimed_by": claimedBy,
		"status":     string(eventmodels.OutboxStatusClaimed),
	}, event)
}

func (r *EventStore) ResetForReplay(ctx context.Context, id string) error {
	_, err := utils.Recorded(r.telemetry, observability.DatastoreOperationResetOutboxEvent, func() (struct{}, error) {
		return struct{}{}, r.resetForReplay(ctx, id)
	})
	return err
}

func (r *EventStore) resetForReplay(ctx context.Context, id string) error {
	event, err := r.findOne(ctx, bson.M{"_id": id})
	if err != nil {
		return err
	}
	if event.Status != eventmodels.OutboxStatusDead {
		return fmt.Errorf("%w: outbox event %s is %s, not DEAD", models.ErrConflict, id, event.Status)
	}
	now := utils.Stamp(time.Now())
	event.ResetForReplay(now)
	return r.persistTransition(ctx, bson.M{
		"_id":    id,
		"status": string(eventmodels.OutboxStatusDead),
	}, event)
}

func (r *EventStore) ownedClaim(ctx context.Context, id, claimedBy string) (eventmodels.OutboxEvent, error) {
	var event eventmodels.OutboxEvent
	err := r.events.FindOne(ctx, bson.M{
		"_id":        id,
		"claimed_by": claimedBy,
		"status":     string(eventmodels.OutboxStatusClaimed),
	}).Decode(&event)
	if errors.Is(err, driver.ErrNoDocuments) {
		return eventmodels.OutboxEvent{}, fmt.Errorf("%w: stale outbox claim for event %s", models.ErrConflict, id)
	}
	if err != nil {
		return eventmodels.OutboxEvent{}, utils.Wrap("load claimed outbox event", err)
	}
	return event, nil
}

func (r *EventStore) persistTransition(ctx context.Context, filter bson.M, event eventmodels.OutboxEvent) error {
	set := bson.M{
		"status":          string(event.Status),
		"attempts":        event.Attempts,
		"replay_count":    event.ReplayCount,
		"next_attempt_at": utils.Stamp(event.NextAttemptAt),
		"claimed_by":      event.ClaimedBy,
		"last_error":      event.LastError,
	}
	unset := bson.M{}
	if event.LeaseExpiresAt != nil {
		set["lease_expires_at"] = utils.Stamp(*event.LeaseExpiresAt)
	} else {
		unset["lease_expires_at"] = ""
	}
	if event.PublishedAt != nil {
		set["published_at"] = utils.Stamp(*event.PublishedAt)
	} else {
		unset["published_at"] = ""
	}
	update := bson.M{"$set": set}
	if len(unset) > 0 {
		update["$unset"] = unset
	}
	var updated eventmodels.OutboxEvent
	err := r.events.FindOneAndUpdate(ctx, filter, update,
		options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&updated)
	if errors.Is(err, driver.ErrNoDocuments) {
		return fmt.Errorf("%w: stale outbox transition for event %s", models.ErrConflict, event.ID)
	}
	if err != nil {
		return utils.Wrap("persist outbox transition", err)
	}
	return nil
}

func (r *EventStore) findOne(ctx context.Context, filter bson.M) (eventmodels.OutboxEvent, error) {
	var event eventmodels.OutboxEvent
	if err := r.events.FindOne(ctx, filter).Decode(&event); err != nil {
		return eventmodels.OutboxEvent{}, utils.WrapNotFound("outbox event", err)
	}
	return event, nil
}
