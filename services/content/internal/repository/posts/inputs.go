package posts

import (
	"time"

	postmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/posts"
)

type ListInput struct {
	Page  int
	Limit int
}

type AuthorInput struct {
	AuthorID string
	Page     int
	Limit    int
}

type TagInput struct {
	Tag   string
	Page  int
	Limit int
}

type UpdateInput struct {
	Title         *string
	Body          *string
	Slug          *string
	ImageURL      *string
	Tags          []string
	Summary       *string
	SummaryStatus *postmodels.SummaryStatus
}

type SetSummaryInput struct {
	Summary       string
	BaseUpdatedAt time.Time
}

type MarkSummaryFailedInput struct {
	BaseUpdatedAt time.Time
}
