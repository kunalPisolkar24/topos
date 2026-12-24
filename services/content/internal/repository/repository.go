// Package repository adapts the Mongo collections to the service's domain models.
package repository

import (
	"context"

	driver "go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/content/internal/repository/chats"
)

type Mongo struct {
	*chats.ChatStore
}

var _ chats.ChatRepository = (*chats.ChatStore)(nil)

func New(ctx context.Context, database *driver.Database, telemetry observability.Telemetry) (*Mongo, error) {
	store, err := chats.NewStore(ctx, database, telemetry)
	if err != nil {
		return nil, err
	}
	return &Mongo{ChatStore: store}, nil
}
