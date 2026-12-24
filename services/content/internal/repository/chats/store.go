package chats

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	driver "go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
)

type ChatStore struct {
	chats     *driver.Collection
	messages  *driver.Collection
	telemetry observability.Telemetry
}

var _ ChatRepository = (*ChatStore)(nil)

func NewStore(ctx context.Context, database *driver.Database, telemetry observability.Telemetry) (*ChatStore, error) {
	if err := ensureIndexes(ctx, database); err != nil {
		return nil, fmt.Errorf("repository: ensure indexes: %w", err)
	}
	return &ChatStore{
		chats:     database.Collection(chatsCollection),
		messages:  database.Collection(messagesCollection),
		telemetry: telemetry,
	}, nil
}

func (r *ChatStore) record(operation string, err error, start time.Time) {
	r.telemetry.RecordDatastoreOp(operation, datastoreResult(err), time.Since(start))
}

func (r *ChatStore) recorded[T any](operation string, fn func() (T, error)) (T, error) {
	start := time.Now()
	value, err := fn()
	r.record(operation, err, start)
	return value, err
}

func (r *ChatStore) recordedPair[T any, U any](operation string, fn func() (T, U, error)) (T, U, error) {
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
