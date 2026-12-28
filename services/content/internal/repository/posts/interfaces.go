package posts

import (
	"context"

	postmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/posts"
)

type PostRepository interface {
	Create(ctx context.Context, post postmodels.Post) (postmodels.Post, error)
	Post(ctx context.Context, id string) (postmodels.Post, error)
	PostBySlug(ctx context.Context, slug string) (postmodels.Post, error)
	Update(ctx context.Context, authorID, id string, in UpdateInput) (postmodels.Post, error)
	Delete(ctx context.Context, authorID, id string) error
	SetSummary(ctx context.Context, id string, in SetSummaryInput) (bool, error)
	MarkSummaryFailed(ctx context.Context, id string, in MarkSummaryFailedInput) (bool, error)
	Posts(ctx context.Context, in ListInput) (postmodels.PostPage, error)
	PostsByAuthor(ctx context.Context, in AuthorInput) (postmodels.PostPage, error)
	PostsByTag(ctx context.Context, in TagInput) (postmodels.PostPage, error)
	PostsByIDs(ctx context.Context, ids []string) ([]postmodels.Post, error)
}
