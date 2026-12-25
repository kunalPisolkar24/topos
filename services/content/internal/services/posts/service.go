package posts

import (
	"time"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/content/internal/platform/db"
	eventsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/events"
	postsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/posts"
	tagsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/tags"
)

const maxSlugAttempts = 5

type PostDependencies struct {
	Posts  postsrepo.PostRepository
	Tags   tagsrepo.TagRepository
	Events eventsrepo.EventRepository
	Tx     db.Transactor
	Logger *zap.Logger
	Clock  func() time.Time
}

type postService struct {
	posts  postsrepo.PostRepository
	tags   tagsrepo.TagRepository
	events eventsrepo.EventRepository
	tx     db.Transactor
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
	return &postService{posts: deps.Posts, tags: deps.Tags, events: deps.Events, tx: deps.Tx, logger: logger, clock: clock}
}

var _ PostService = (*postService)(nil)
