package posts

import (
	"context"
	"time"

	postmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/posts"
)

type PostService interface {
	CreatePost(ctx context.Context, authorID string, in CreatePostInput) (postmodels.Post, error)
	GetPost(ctx context.Context, id string) (postmodels.Post, error)
	GetPostBySlug(ctx context.Context, slug string) (postmodels.Post, error)
	ListPosts(ctx context.Context, in ListPostsInput) (postmodels.PostPage, error)
	ListPostsByAuthor(ctx context.Context, authorID string, in ListPostsInput) (postmodels.PostPage, error)
	ListPostsByTag(ctx context.Context, tag string, in ListPostsInput) (postmodels.PostPage, error)
	// GetPostsByIDs loads the found posts in no particular order;
	// missing ids are absent from the result. It is the hydration
	// read for callers holding an id list (search, related, feed).
	GetPostsByIDs(ctx context.Context, ids []string) ([]postmodels.Post, error)
	UpdatePost(ctx context.Context, authorID, id string, in UpdatePostInput) (postmodels.Post, error)
	DeletePost(ctx context.Context, authorID, id string) error
	// SetSummary is the system write behind the summary worker: it
	// applies a generated summary through the conditional repository
	// write and, when that write applies, appends the matching
	// post.updated outbox event in the same transaction. The bool
	// reports whether this call applied the summary — false with a
	// nil error when the summary was already settled.
	SetSummary(ctx context.Context, id string, in SetSummaryInput) (bool, error)
}

type CreatePostInput struct {
	Title    string
	Body     string
	Summary  *string
	Tags     []string
	ImageURL *string
}

// UpdatePostInput is a partial edit: nil pointers (and a nil Tags)
// leave the stored field untouched.
type UpdatePostInput struct {
	Title    *string
	Body     *string
	Tags     []string
	ImageURL *string
}

// SetSummaryInput carries a generated summary and the post version it
// was generated from; BaseUpdatedAt is the post's updated_at at
// generation time, mirroring the repository input.
type SetSummaryInput struct {
	Summary       string
	BaseUpdatedAt time.Time
}

type ListPostsInput struct {
	Page  int
	Limit int
}
