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

// UpdateInput is a partial post edit: a nil pointer (or nil Tags)
// leaves the stored field untouched, a set pointer replaces it.
type UpdateInput struct {
	Title         *string
	Body          *string
	Slug          *string
	ImageURL      *string
	Tags          []string
	Summary       *string
	SummaryStatus *postmodels.SummaryStatus
}

// SetSummaryInput carries a generated summary and the post version it
// was generated from. BaseUpdatedAt is the post's updated_at at
// generation time; the write applies only while the post still sits at
// that version with a PENDING summary, which is what makes worker
// redeliveries and stale generations harmless.
type SetSummaryInput struct {
	Summary       string
	BaseUpdatedAt time.Time
}
