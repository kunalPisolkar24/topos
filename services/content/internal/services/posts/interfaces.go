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
	GetPostsByIDs(ctx context.Context, ids []string) ([]postmodels.Post, error)
	UpdatePost(ctx context.Context, authorID, id string, in UpdatePostInput) (postmodels.Post, error)
	DeletePost(ctx context.Context, authorID, id string) error
	SetSummary(ctx context.Context, id string, in SetSummaryInput) (bool, error)
	MarkSummaryFailed(ctx context.Context, id string, in MarkSummaryFailedInput) (bool, error)
}

type CreatePostInput struct {
	Title    string
	Body     string
	Summary  *string
	Tags     []string
	ImageURL *string
}

type UpdatePostInput struct {
	Title    *string
	Body     *string
	Tags     []string
	ImageURL *string
}

type SetSummaryInput struct {
	Summary       string
	BaseUpdatedAt time.Time
}

type MarkSummaryFailedInput struct {
	BaseUpdatedAt time.Time
}

type ListPostsInput struct {
	Page  int
	Limit int
}
