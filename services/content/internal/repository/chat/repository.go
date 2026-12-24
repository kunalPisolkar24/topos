package chat

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	driver "go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/kunalPisolkar24/detectAI/services/chats/internal/models"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/observability"
)

type Mongo struct {
	chats     *driver.Collection
	messages  *driver.Collection
	telemetry observability.Telemetry
}

var _ Repository = (*Mongo)(nil)

func New(ctx context.Context, database *driver.Database, telemetry observability.Telemetry) (*Mongo, error) {
	if err := ensureIndexes(ctx, database); err != nil {
		return nil, fmt.Errorf("repository: ensure indexes: %w", err)
	}
	return &Mongo{
		chats:     database.Collection(chatsCollection),
		messages:  database.Collection(messagesCollection),
		telemetry: telemetry,
	}, nil
}

func (r *Mongo) record(operation string, err error, start time.Time) {
	r.telemetry.RecordDatastoreOp(operation, datastoreResult(err), time.Since(start))
}

func (r *Mongo) recorded[T any](operation string, fn func() (T, error)) (T, error) {
	start := time.Now()
	value, err := fn()
	r.record(operation, err, start)
	return value, err
}

func (r *Mongo) recordedPair[T any, U any](operation string, fn func() (T, U, error)) (T, U, error) {
	start := time.Now()
	first, second, err := fn()
	r.record(operation, err, start)
	return first, second, err
}

func datastoreResult(err error) observability.DatastoreResult {
	switch {
	case err == nil:
		return observability.DatastoreOK
	case errors.Is(err, models.ErrNotFound):
		return observability.DatastoreNotFound
	case errors.Is(err, models.ErrConflict):
		return observability.DatastoreConflict
	case errors.Is(err, models.ErrInvalidCursor):
		return observability.DatastoreInvalidCursor
	case errors.Is(err, models.ErrUnavailable):
		return observability.DatastoreUnavailable
	default:
		return observability.DatastoreError
	}
}

// stamp truncates a timestamp to the precision bson stores datetimes at, so a
// timestamp the repository hands back matches the one it wrote.
func stamp(value time.Time) time.Time {
	return value.UTC().Truncate(time.Millisecond)
}

// wrap classifies a driver fault: an unreachable source is the shared
// sentinel, so the transport layer can map it without the driver.
func wrap(op string, err error) error {
	if driver.IsNetworkError(err) || driver.IsTimeout(err) {
		return fmt.Errorf("repository: %s: %w: %w", op, models.ErrUnavailable, err)
	}
	return fmt.Errorf("repository: %s: %w", op, err)
}

// ensureIndexes creates the data-model indexes; an identical existing index is a server no-op.
func ensureIndexes(ctx context.Context, database *driver.Database) error {
	_, err := database.Collection(chatsCollection).Indexes().CreateMany(ctx, []driver.IndexModel{
		{Keys: bson.D{{Key: "user_id", Value: 1}, {Key: "updated_at", Value: -1}, {Key: "_id", Value: -1}}},
	})
	if err != nil {
		return fmt.Errorf("chats: %w", err)
	}
	_, err = database.Collection(messagesCollection).Indexes().CreateMany(ctx, []driver.IndexModel{
		{Keys: bson.D{{Key: "chat_id", Value: 1}, {Key: "created_at", Value: -1}, {Key: "_id", Value: -1}}},
	})
	if err != nil {
		return fmt.Errorf("messages: %w", err)
	}
	return nil
}
