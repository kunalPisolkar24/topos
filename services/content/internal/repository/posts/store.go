package posts

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	driver "go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/content/internal/repository/utils"
)

type PostStore struct {
	posts     *driver.Collection
	telemetry observability.Telemetry
}

var _ PostRepository = (*PostStore)(nil)

func NewStore(ctx context.Context, database *driver.Database, telemetry observability.Telemetry) (*PostStore, error) {
	if err := utils.EnsureIndexes(ctx, database, postsCollection, []driver.IndexModel{
		{Keys: bson.D{{Key: "author_id", Value: 1}, {Key: "created_at", Value: -1}, {Key: "_id", Value: -1}}, Options: options.Index().SetName("author_id_created_at")},
		{Keys: bson.D{{Key: "tags", Value: 1}, {Key: "created_at", Value: -1}, {Key: "_id", Value: -1}}, Options: options.Index().SetName("tags_created_at")},
		{Keys: bson.D{{Key: "created_at", Value: -1}, {Key: "_id", Value: -1}}, Options: options.Index().SetName("created_at_desc")},
		{Keys: bson.D{{Key: "slug", Value: 1}}, Options: options.Index().SetUnique(true).SetName("slug_unique")},
	}); err != nil {
		return nil, fmt.Errorf("repository: ensure indexes: %w", err)
	}
	return &PostStore{
		posts:     database.Collection(postsCollection),
		telemetry: telemetry,
	}, nil
}
