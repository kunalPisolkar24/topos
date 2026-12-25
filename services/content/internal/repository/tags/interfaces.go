package tags

import (
	"context"

	tagmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/tags"
)

type TagRepository interface {
	CreateOrFind(ctx context.Context, name string) (tagmodels.Tag, error)
	Tags(ctx context.Context, in SearchInput) (tagmodels.TagPage, error)
}
