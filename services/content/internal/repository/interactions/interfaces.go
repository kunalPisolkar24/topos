package interactions

import (
	"context"

	interactionmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/interactions"
)

type InteractionRepository interface {
	Record(ctx context.Context, in interactionmodels.PostInteraction) (interactionmodels.PostInteraction, error)
	FindByUserPostAndKind(ctx context.Context, userID, postID string, kind interactionmodels.Kind) (interactionmodels.PostInteraction, error)
	DeleteInteraction(ctx context.Context, id string) error
	ListStates(ctx context.Context, userID string, postIDs []string) (map[string]interactionmodels.State, error)
}
