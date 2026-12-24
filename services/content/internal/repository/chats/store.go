package chats

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	driver "go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/content/internal/repository/utils"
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

// ensureIndexes creates the data-model indexes; an identical existing index is a server no-op.
func ensureIndexes(ctx context.Context, database *driver.Database) error {
	if err := utils.EnsureIndexes(ctx, database, chatsCollection, []driver.IndexModel{
		{Keys: bson.D{{Key: "user_id", Value: 1}, {Key: "updated_at", Value: -1}, {Key: "_id", Value: -1}}},
	}); err != nil {
		return err
	}
	return utils.EnsureIndexes(ctx, database, messagesCollection, []driver.IndexModel{
		{Keys: bson.D{{Key: "chat_id", Value: 1}, {Key: "created_at", Value: -1}, {Key: "_id", Value: -1}}},
	})
}
