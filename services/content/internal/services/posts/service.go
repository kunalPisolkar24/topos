package posts

import (
	"time"

	"go.uber.org/zap"

	postsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/posts"
	tagsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/tags"
)

// maxSlugAttempts bounds the create retry: a slug collision regenerates
// with a fresh timestamp, and the unique index stays the final authority.
const maxSlugAttempts = 5

type PostDependencies struct {
	Posts  postsrepo.PostRepository
	Tags   tagsrepo.TagRepository
	Logger *zap.Logger
	Clock  func() time.Time
}

type postService struct {
	posts  postsrepo.PostRepository
	tags   tagsrepo.TagRepository
	logger *zap.Logger
	clock  func() time.Time
}

func NewPostService(deps PostDependencies) PostService {
	logger := deps.Logger
	if logger == nil {
		logger = zap.NewNop()
	}
	clock := deps.Clock
	if clock == nil {
		clock = time.Now
	}
	return &postService{posts: deps.Posts, tags: deps.Tags, logger: logger, clock: clock}
}

var _ PostService = (*postService)(nil)
