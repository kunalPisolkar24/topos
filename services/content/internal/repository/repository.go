// Package repository adapts the Mongo collections to the service's domain models.
package repository

import (
	"context"

	driver "go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/content/internal/repository/chats"
	"github.com/kunalPisolkar24/topos/services/content/internal/repository/interactions"
	"github.com/kunalPisolkar24/topos/services/content/internal/repository/posts"
	"github.com/kunalPisolkar24/topos/services/content/internal/repository/tags"
)

type Mongo struct {
	*chats.ChatStore
	*tags.TagStore
	*posts.PostStore
	*interactions.InteractionStore
}

var _ chats.ChatRepository = (*chats.ChatStore)(nil)
var _ tags.TagRepository = (*tags.TagStore)(nil)
var _ posts.PostRepository = (*posts.PostStore)(nil)
var _ interactions.InteractionRepository = (*interactions.InteractionStore)(nil)

func New(ctx context.Context, database *driver.Database, telemetry observability.Telemetry) (*Mongo, error) {
	chatStore, err := chats.NewStore(ctx, database, telemetry)
	if err != nil {
		return nil, err
	}
	tagStore, err := tags.NewStore(ctx, database, telemetry)
	if err != nil {
		return nil, err
	}
	postStore, err := posts.NewStore(ctx, database, telemetry)
	if err != nil {
		return nil, err
	}
	interactionStore, err := interactions.NewStore(ctx, database, telemetry)
	if err != nil {
		return nil, err
	}
	return &Mongo{ChatStore: chatStore, TagStore: tagStore, PostStore: postStore, InteractionStore: interactionStore}, nil
}
