package interactions

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	driver "go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/content/internal/repository/utils"
)

type InteractionStore struct {
	interactions *driver.Collection
	telemetry    observability.Telemetry
}

var _ InteractionRepository = (*InteractionStore)(nil)

func NewStore(ctx context.Context, database *driver.Database, telemetry observability.Telemetry) (*InteractionStore, error) {
	if err := utils.EnsureIndexes(ctx, database, interactionsCollection, []driver.IndexModel{
		{Keys: bson.D{{Key: "user_id", Value: 1}, {Key: "post_id", Value: 1}, {Key: "kind", Value: 1}}, Options: options.Index().SetUnique(true).SetName("user_id_post_id_kind_unique")},
		{Keys: bson.D{{Key: "user_id", Value: 1}, {Key: "created_at", Value: -1}}, Options: options.Index().SetName("user_id_created_at")},
	}); err != nil {
		return nil, fmt.Errorf("repository: ensure indexes: %w", err)
	}
	return &InteractionStore{
		interactions: database.Collection(interactionsCollection),
		telemetry:    telemetry,
	}, nil
}
