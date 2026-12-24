package events

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	driver "go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	eventmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/events"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/content/internal/repository/utils"
)

type EventStore struct {
	events    *driver.Collection
	counters  *driver.Collection
	telemetry observability.Telemetry
}

var _ EventRepository = (*EventStore)(nil)

func NewStore(ctx context.Context, database *driver.Database, telemetry observability.Telemetry) (*EventStore, error) {
	if err := utils.EnsureIndexes(ctx, database, eventsCollection, []driver.IndexModel{
		// Claim scans: due PENDING events oldest-first, and CLAIMED
		// events whose lease has lapsed.
		{Keys: bson.D{{Key: "status", Value: 1}, {Key: "next_attempt_at", Value: 1}, {Key: "created_at", Value: 1}, {Key: "_id", Value: 1}}, Options: options.Index().SetName("status_next_attempt_created")},
		{Keys: bson.D{{Key: "status", Value: 1}, {Key: "lease_expires_at", Value: 1}, {Key: "_id", Value: 1}}, Options: options.Index().SetName("status_lease_expiry")},
		// One sequence value per aggregate, ever.
		{Keys: bson.D{{Key: "aggregate_id", Value: 1}, {Key: "seq", Value: 1}}, Options: options.Index().SetUnique(true).SetName("aggregate_seq_unique")},
		// Retention cleanup: partial TTLs expire only terminal states.
		// PENDING and CLAIMED must never expire — an undelivered event
		// deleted by TTL is silent data loss.
		{Keys: bson.D{{Key: "published_at", Value: 1}}, Options: options.Index().
			SetExpireAfterSeconds(int32(eventmodels.PublishedRetentionDays * secondsPerDay)).
			SetPartialFilterExpression(bson.M{"status": string(eventmodels.OutboxStatusPublished)}).
			SetName("published_ttl")},
		{Keys: bson.D{{Key: "created_at", Value: 1}}, Options: options.Index().
			SetExpireAfterSeconds(int32(eventmodels.DeadRetentionDays * secondsPerDay)).
			SetPartialFilterExpression(bson.M{"status": string(eventmodels.OutboxStatusDead)}).
			SetName("dead_ttl")},
	}); err != nil {
		return nil, fmt.Errorf("repository: ensure indexes: %w", err)
	}
	return &EventStore{
		events:    database.Collection(eventsCollection),
		counters:  database.Collection(countersCollection),
		telemetry: telemetry,
	}, nil
}
