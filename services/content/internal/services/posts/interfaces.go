package posts

import (
	"context"

	postmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/posts"
)

type PostService interface {
	CreatePost(ctx context.Context, authorID string, in CreatePostInput) (postmodels.Post, error)
	GetPost(ctx context.Context, id string) (postmodels.Post, error)
	GetPostBySlug(ctx context.Context, slug string) (postmodels.Post, error)
	ListPosts(ctx context.Context, in ListPostsInput) (postmodels.PostPage, error)
	ListPostsByAuthor(ctx context.Context, authorID string, in ListPostsInput) (postmodels.PostPage, error)
	ListPostsByTag(ctx context.Context, tag string, in ListPostsInput) (postmodels.PostPage, error)
	UpdatePost(ctx context.Context, authorID, id string, in UpdatePostInput) (postmodels.Post, error)
	DeletePost(ctx context.Context, authorID, id string) error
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

type ListPostsInput struct {
	Page  int
	Limit int
}
