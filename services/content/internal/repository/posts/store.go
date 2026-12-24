package posts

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

type PostStore struct {
	posts     *driver.Collection
	telemetry observability.Telemetry
}

var _ PostRepository = (*PostStore)(nil)

func NewStore(ctx context.Context, database *driver.Database, telemetry observability.Telemetry) (*PostStore, error) {
	if err := ensureIndexes(ctx, database); err != nil {
		return nil, fmt.Errorf("repository: ensure indexes: %w", err)
	}
	return &PostStore{
		posts:     database.Collection(postsCollection),
		telemetry: telemetry,
	}, nil
}

func (r *PostStore) record(operation string, err error, start time.Time) {
	r.telemetry.RecordDatastoreOp(operation, datastoreResult(err), time.Since(start))
}

func (r *PostStore) recorded[T any](operation string, fn func() (T, error)) (T, error) {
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
	_, err := database.Collection(postsCollection).Indexes().CreateMany(ctx, []driver.IndexModel{
		{Keys: bson.D{{Key: "author_id", Value: 1}, {Key: "created_at", Value: -1}, {Key: "_id", Value: -1}}, Options: options.Index().SetName("author_id_created_at")},
		{Keys: bson.D{{Key: "tags", Value: 1}, {Key: "created_at", Value: -1}, {Key: "_id", Value: -1}}, Options: options.Index().SetName("tags_created_at")},
		{Keys: bson.D{{Key: "created_at", Value: -1}, {Key: "_id", Value: -1}}, Options: options.Index().SetName("created_at_desc")},
		{Keys: bson.D{{Key: "slug", Value: 1}}, Options: options.Index().SetUnique(true).SetName("slug_unique")},
	})
	if err != nil {
		return fmt.Errorf("posts: %w", err)
	}
	return nil
}
