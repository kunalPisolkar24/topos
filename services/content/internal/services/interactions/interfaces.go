package interactions

import (
	"context"

	interactionmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/interactions"
)

// InteractionService is the post-interaction use-case contract. Every
// method threads the caller's user id — an interaction is always the
// caller's own — and toggle reads answer the new state.
type InteractionService interface {
	// RecordView stores a view of the post by the user. Recording is
	// idempotent: a repeated view changes nothing.
	RecordView(ctx context.Context, userID, postID string) error
	// ToggleLike likes the post when not yet liked and unlikes it
	// otherwise. The returned bool is the new state: true means liked.
	ToggleLike(ctx context.Context, userID, postID string) (bool, error)
	// ToggleSave saves the post when not yet saved and unsaves it
	// otherwise. The returned bool is the new state: true means saved.
	ToggleSave(ctx context.Context, userID, postID string) (bool, error)
	// States folds the user's stored interactions across the given
	// posts into per-post states. Posts with none are absent.
	States(ctx context.Context, userID string, postIDs []string) (map[string]interactionmodels.State, error)
}
