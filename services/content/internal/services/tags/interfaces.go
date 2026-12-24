package tags

import (
	"context"

	tagmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/tags"
)

type TagService interface {
	GetTags(ctx context.Context, in GetTagsInput) (tagmodels.TagPage, error)
}

type GetTagsInput struct {
	Query  string
	Cursor string
	Limit  int
}
