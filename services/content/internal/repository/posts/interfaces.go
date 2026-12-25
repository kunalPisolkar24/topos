package posts

import (
	"context"

	postmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/posts"
)

// PostRepository is the post data-access contract. Reads are public;
// writes thread the author's id — a post missing or not authored by
// the caller answers models.ErrNotFound on update and delete.
type PostRepository interface {
	// Create inserts the post, filling a server id and timestamps when
	// unset. A slug owned by another post answers models.ErrConflict;
	// retrying with a regenerated slug is the caller's loop.
	Create(ctx context.Context, post postmodels.Post) (postmodels.Post, error)
	Post(ctx context.Context, id string) (postmodels.Post, error)
	PostBySlug(ctx context.Context, slug string) (postmodels.Post, error)
	Update(ctx context.Context, authorID, id string, in UpdateInput) (postmodels.Post, error)
	Delete(ctx context.Context, authorID, id string) error
	// SetSummary is the system write behind the summary worker: it
	// applies a generated summary only while the post is still PENDING
	// at the input's base version, without bumping updated_at. It
	// reports whether this call applied the write — false with a nil
	// error when the summary was already settled (an idempotent
	// redelivery), models.ErrConflict when the base moved on while
	// still PENDING, and models.ErrNotFound when the post is gone.
	SetSummary(ctx context.Context, id string, in SetSummaryInput) (bool, error)
	// Posts, PostsByAuthor, and PostsByTag page newest-first on the
	// offset (page, limit) request, with the filtered totals attached.
	Posts(ctx context.Context, in ListInput) (postmodels.PostPage, error)
	PostsByAuthor(ctx context.Context, in AuthorInput) (postmodels.PostPage, error)
	PostsByTag(ctx context.Context, in TagInput) (postmodels.PostPage, error)
	// PostsByIDs returns the found posts in no particular order;
	// missing or malformed ids are dropped.
	PostsByIDs(ctx context.Context, ids []string) ([]postmodels.Post, error)
}
