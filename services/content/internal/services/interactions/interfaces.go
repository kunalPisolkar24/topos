package interactions

import (
	"context"

	interactionmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/interactions"
)

type InteractionService interface {
	RecordView(ctx context.Context, userID, postID string) error
	ToggleLike(ctx context.Context, userID, postID string) (bool, error)
	ToggleSave(ctx context.Context, userID, postID string) (bool, error)
	States(ctx context.Context, userID string, postIDs []string) (map[string]interactionmodels.State, error)
}
