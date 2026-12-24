package tags

import (
	"context"
	"strings"

	tagmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/tags"
	tagsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/tags"
)

func (s *tagService) GetTags(ctx context.Context, in GetTagsInput) (tagmodels.TagPage, error) {
	return s.tags.Tags(ctx, tagsrepo.SearchInput{
		Query:  strings.TrimSpace(in.Query),
		Cursor: in.Cursor,
		Limit:  tagmodels.ClampTagsLimit(in.Limit),
	})
}
