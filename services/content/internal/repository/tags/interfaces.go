package tags

import (
	"context"

	tagmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/tags"
)

// TagRepository is the tag data-access contract. Tags are a listing
// index derived from posts: the tag collection holds one document per
// distinct name, created on demand by CreateOrFind.
type TagRepository interface {
	// CreateOrFind returns the tag with the given name, creating it on
	// first sight. Concurrent creation of the same name settles on the
	// one stored document.
	CreateOrFind(ctx context.Context, name string) (tagmodels.Tag, error)
	// Tags searches names case-insensitively, ascending on the
	// (name, _id) keyset; an empty cursor is the first page and the
	// next-cursor return is empty at the end.
	Tags(ctx context.Context, in SearchInput) (tagmodels.TagPage, error)
}
