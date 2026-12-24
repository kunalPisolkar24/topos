package posts

import (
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
	// ApprovedByID applies only when non-empty; direct author edits
	// leave the stored reviewer attribution untouched.
	ApprovedByID string
}
