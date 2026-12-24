package tags

import (
	tagsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/tags"
)

type TagDependencies struct {
	Tags tagsrepo.TagRepository
}

type tagService struct {
	tags tagsrepo.TagRepository
}

func NewTagService(deps TagDependencies) TagService {
	return &tagService{tags: deps.Tags}
}

var _ TagService = (*tagService)(nil)
