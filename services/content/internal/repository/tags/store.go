package tags

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	driver "go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
)

type TagStore struct {
	tags      *driver.Collection
	telemetry observability.Telemetry
}

var _ TagRepository = (*TagStore)(nil)

func NewStore(ctx context.Context, database *driver.Database, telemetry observability.Telemetry) (*TagStore, error) {
	if err := ensureIndexes(ctx, database); err != nil {
		return nil, fmt.Errorf("repository: ensure indexes: %w", err)
	}
	return &TagStore{
		tags:      database.Collection(tagsCollection),
		telemetry: telemetry,
	}, nil
}

func (r *TagStore) record(operation string, err error, start time.Time) {
	r.telemetry.RecordDatastoreOp(operation, datastoreResult(err), time.Since(start))
}

func (r *TagStore) recorded[T any](operation string, fn func() (T, error)) (T, error) {
	start := time.Now()
	value, err := fn()
	r.record(operation, err, start)
	return value, err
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
	_, err := database.Collection(tagsCollection).Indexes().CreateMany(ctx, []driver.IndexModel{
		{Keys: bson.D{{Key: "name", Value: 1}}, Options: options.Index().SetUnique(true).SetName("name_unique")},
	})
	if err != nil {
		return fmt.Errorf("tags: %w", err)
	}
	return nil
}
