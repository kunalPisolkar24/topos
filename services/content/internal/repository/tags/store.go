package tags

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	driver "go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/content/internal/repository/utils"
)

type TagStore struct {
	tags      *driver.Collection
	telemetry observability.Telemetry
}

var _ TagRepository = (*TagStore)(nil)

func NewStore(ctx context.Context, database *driver.Database, telemetry observability.Telemetry) (*TagStore, error) {
	if err := utils.EnsureIndexes(ctx, database, tagsCollection, []driver.IndexModel{
		{Keys: bson.D{{Key: "name", Value: 1}}, Options: options.Index().SetUnique(true).SetName("name_unique")},
	}); err != nil {
		return nil, fmt.Errorf("repository: ensure indexes: %w", err)
	}
	return &TagStore{
		tags:      database.Collection(tagsCollection),
		telemetry: telemetry,
	}, nil
}
