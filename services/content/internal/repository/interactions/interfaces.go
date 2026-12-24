package interactions

import (
	"context"

	interactionmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/interactions"
)

// InteractionRepository is the post-interaction data-access contract.
// One document exists per (user, post, kind) pair, so a specific
// interaction that is not stored answers models.ErrNotFound.
type InteractionRepository interface {
	// Record upserts one interaction on its (user, post, kind) triple,
	// filling a server id and timestamp when unset. When the triple is
	// already stored the existing document wins unchanged: its id and
	// created_at are returned, never overwritten.
	Record(ctx context.Context, in interactionmodels.PostInteraction) (interactionmodels.PostInteraction, error)
	FindByUserPostAndKind(ctx context.Context, userID, postID string, kind interactionmodels.Kind) (interactionmodels.PostInteraction, error)
	// DeleteInteraction is prefixed, unlike posts.Delete, so the
	// embedded stores stay unambiguous through the Mongo aggregator.
	DeleteInteraction(ctx context.Context, id string) error
	// ListStates folds every stored interaction of one user across the
	// given posts into per-post states. Posts with none are absent.
	ListStates(ctx context.Context, userID string, postIDs []string) (map[string]interactionmodels.State, error)
}
