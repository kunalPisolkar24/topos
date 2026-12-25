package cache

import (
	"context"
	"errors"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	postmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/posts"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/coalescer"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/decorator"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/keys"
	postsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/posts"
)

func (s *CachedPosts) Create(ctx context.Context, post postmodels.Post) (postmodels.Post, error) {
	var created postmodels.Post
	err := s.meta.Write(ctx, keys.PostSlugResource(post.Slug), func(ctx context.Context) error {
		stored, err := s.repo.Create(ctx, post)
		if err != nil {
			return err
		}
		created = stored
		s.putPost(ctx, stored)
		s.clearMiss(ctx, stored)
		s.invalidateLists(ctx, &stored, nil)
		return nil
	})
	return created, err
}

func (s *CachedPosts) Post(ctx context.Context, id string) (postmodels.Post, error) {
	return s.cachedPost(ctx, keys.PostResource(id), func(ctx context.Context) (postmodels.Post, error) {
		return s.repo.Post(ctx, id)
	})
}

func (s *CachedPosts) PostBySlug(ctx context.Context, slug string) (postmodels.Post, error) {
	return s.cachedPost(ctx, keys.PostSlugResource(slug), func(ctx context.Context) (postmodels.Post, error) {
		return s.repo.PostBySlug(ctx, slug)
	})
}

func (s *CachedPosts) Update(ctx context.Context, authorID, id string, in postsrepo.UpdateInput) (postmodels.Post, error) {
	var updated postmodels.Post
	err := s.meta.Write(ctx, keys.PostResource(id), func(ctx context.Context) error {
		// The pre-read only enumerates invalidation keys; the scoped
		// repository update stays the authority on the write itself.
		existing, _ := s.repo.Post(ctx, id)
		stored, err := s.repo.Update(ctx, authorID, id, in)
		if err != nil {
			return err
		}
		updated = stored
		s.putPost(ctx, stored)
		s.clearMiss(ctx, stored)
		if existing.ID != "" && existing.Slug != stored.Slug {
			s.meta.InvalidateKeys(ctx,
				keys.DataKey(keys.PostSlugResource(existing.Slug)),
				keys.MissKey(keys.PostSlugResource(existing.Slug)),
			)
		}
		var previous *postmodels.Post
		if existing.ID != "" {
			previous = &existing
		}
		s.invalidateLists(ctx, &stored, previous)
		return nil
	})
	return updated, err
}

// SetSummary delegates the conditional write to the repository and,
// when it applied, drops the post and list entries the new summary
// makes stale. A no-op redelivery changes nothing, so it invalidates
// nothing.
func (s *CachedPosts) SetSummary(ctx context.Context, id string, in postsrepo.SetSummaryInput) (bool, error) {
	var applied bool
	err := s.meta.Write(ctx, keys.PostResource(id), func(ctx context.Context) error {
		existing, _ := s.repo.Post(ctx, id)
		done, err := s.repo.SetSummary(ctx, id, in)
		if err != nil {
			return err
		}
		applied = done
		if !done {
			return nil
		}
		s.meta.InvalidateKeys(ctx, keys.DataKey(keys.PostResource(id)))
		if existing.ID != "" {
			s.meta.InvalidateKeys(ctx, keys.DataKey(keys.PostSlugResource(existing.Slug)))
			s.invalidateLists(ctx, &existing, nil)
		}
		return nil
	})
	return applied, err
}

func (s *CachedPosts) Delete(ctx context.Context, authorID, id string) error {
	return s.meta.Write(ctx, keys.PostResource(id), func(ctx context.Context) error {
		existing, _ := s.repo.Post(ctx, id)
		if err := s.repo.Delete(ctx, authorID, id); err != nil {
			return err
		}
		s.meta.InvalidateKeys(ctx, keys.DataKey(keys.PostResource(id)))
		s.meta.MarkMissing(ctx, keys.PostResource(id))
		if existing.ID != "" {
			s.meta.InvalidateKeys(ctx, keys.DataKey(keys.PostSlugResource(existing.Slug)))
			s.meta.MarkMissing(ctx, keys.PostSlugResource(existing.Slug))
			s.invalidateLists(ctx, nil, &existing)
		}
		return nil
	})
}

func (s *CachedPosts) Posts(ctx context.Context, in postsrepo.ListInput) (postmodels.PostPage, error) {
	page, limit := postmodels.NormalizePage(in.Page, in.Limit)
	if page != 1 {
		return s.repo.Posts(ctx, in)
	}
	full, err := s.cachedFirstPage(ctx, keys.LatestPostsResource(), func(ctx context.Context) (postmodels.PostPage, error) {
		return s.repo.Posts(ctx, postsrepo.ListInput{Page: 1, Limit: postmodels.MaxPostsLimit})
	})
	if err != nil {
		return postmodels.PostPage{}, err
	}
	return trimPostPage(full, limit), nil
}

func (s *CachedPosts) PostsByAuthor(ctx context.Context, in postsrepo.AuthorInput) (postmodels.PostPage, error) {
	page, limit := postmodels.NormalizePage(in.Page, in.Limit)
	if page != 1 {
		return s.repo.PostsByAuthor(ctx, in)
	}
	full, err := s.cachedFirstPage(ctx, keys.AuthorPostsResource(in.AuthorID), func(ctx context.Context) (postmodels.PostPage, error) {
		return s.repo.PostsByAuthor(ctx, postsrepo.AuthorInput{AuthorID: in.AuthorID, Page: 1, Limit: postmodels.MaxPostsLimit})
	})
	if err != nil {
		return postmodels.PostPage{}, err
	}
	return trimPostPage(full, limit), nil
}

func (s *CachedPosts) PostsByTag(ctx context.Context, in postsrepo.TagInput) (postmodels.PostPage, error) {
	page, limit := postmodels.NormalizePage(in.Page, in.Limit)
	if page != 1 {
		return s.repo.PostsByTag(ctx, in)
	}
	full, err := s.cachedFirstPage(ctx, keys.TagPostsResource(in.Tag), func(ctx context.Context) (postmodels.PostPage, error) {
		return s.repo.PostsByTag(ctx, postsrepo.TagInput{Tag: in.Tag, Page: 1, Limit: postmodels.MaxPostsLimit})
	})
	if err != nil {
		return postmodels.PostPage{}, err
	}
	return trimPostPage(full, limit), nil
}

func (s *CachedPosts) PostsByIDs(ctx context.Context, ids []string) ([]postmodels.Post, error) {
	return s.repo.PostsByIDs(ctx, ids)
}

// cachedPost is the meta load-through shared by the id and slug reads:
// the negative marker is keyed by the lookup resource actually asked
// for, while a fill populates both keys.
func (s *CachedPosts) cachedPost(ctx context.Context, resource string, fetch func(context.Context) (postmodels.Post, error)) (postmodels.Post, error) {
	return loadThrough(s.meta, ctx, "post", resource,
		func(ctx context.Context) (postmodels.Post, bool, error) {
			if post, ok := s.readPostCache(ctx, resource); ok {
				return post, true, nil
			}
			if s.meta.Missing(ctx, resource) {
				return postmodels.Post{}, false, models.ErrNotFound
			}
			return postmodels.Post{}, false, nil
		},
		func(ctx context.Context) (postmodels.Post, error) {
			post, err := fetch(ctx)
			if err != nil {
				if errors.Is(err, models.ErrNotFound) {
					s.meta.MarkMissing(ctx, resource)
				}
				return postmodels.Post{}, err
			}
			s.putPost(ctx, post)
			return post, nil
		})
}

func (s *CachedPosts) readPostCache(ctx context.Context, resource string) (postmodels.Post, bool) {
	var entry postEnvelope
	_, ok, err := decorator.TryGet(ctx, &s.meta, s.meta.Ops.Get, keys.DataKey(resource), &entry, func(e postEnvelope) bool {
		return e.Version == envelopeVersion
	})
	if err != nil || !ok {
		return postmodels.Post{}, false
	}
	if entry.Post.Tags == nil {
		entry.Post.Tags = []string{}
	}
	return entry.Post, true
}

func (s *CachedPosts) putPost(ctx context.Context, post postmodels.Post) {
	entry := postEnvelope{Version: envelopeVersion, Post: post}
	s.meta.Put(ctx, keys.DataKey(keys.PostResource(post.ID)), entry, keys.PostMetaTTL)
	s.meta.Put(ctx, keys.DataKey(keys.PostSlugResource(post.Slug)), entry, keys.PostMetaTTL)
}

func (s *CachedPosts) clearMiss(ctx context.Context, post postmodels.Post) {
	s.meta.InvalidateKeys(ctx,
		keys.MissKey(keys.PostResource(post.ID)),
		keys.MissKey(keys.PostSlugResource(post.Slug)),
	)
}

// invalidateLists drops every list entry the pre- or post-write post
// could appear in: latest, its author's, and each of its tags'.
func (s *CachedPosts) invalidateLists(ctx context.Context, current, previous *postmodels.Post) {
	listKeys := []string{keys.DataKey(keys.LatestPostsResource())}
	authors := make(map[string]struct{})
	tags := make(map[string]struct{})
	for _, post := range []*postmodels.Post{current, previous} {
		if post == nil {
			continue
		}
		authors[post.AuthorID] = struct{}{}
		for _, tag := range post.Tags {
			tags[tag] = struct{}{}
		}
	}
	for authorID := range authors {
		listKeys = append(listKeys, keys.DataKey(keys.AuthorPostsResource(authorID)))
	}
	for tag := range tags {
		listKeys = append(listKeys, keys.DataKey(keys.TagPostsResource(tag)))
	}
	s.list.InvalidateKeys(ctx, listKeys...)
}

func (s *CachedPosts) cachedFirstPage(ctx context.Context, resource string, fetch func(context.Context) (postmodels.PostPage, error)) (postmodels.PostPage, error) {
	return coalescer.Coalesce(s.list.Flights, ctx, keys.FlightKey("posts", resource), func(ctx context.Context) (postmodels.PostPage, error) {
		return decorator.ReadThrough(ctx, &s.list, resource, models.ErrNotFound,
			func(ctx context.Context) (postmodels.PostPage, bool) {
				return s.readPostPageCache(ctx, resource)
			},
			fetch,
			func(ctx context.Context, page postmodels.PostPage) {
				s.list.Put(ctx, keys.DataKey(resource), postPageEnvelope{Version: envelopeVersion, Page: page}, keys.PostListTTL)
			},
			func(err error) bool { return false },
		)
	})
}

func (s *CachedPosts) readPostPageCache(ctx context.Context, resource string) (postmodels.PostPage, bool) {
	var entry postPageEnvelope
	_, ok, _ := decorator.TryGet(ctx, &s.list, s.list.Ops.Get, keys.DataKey(resource), &entry, func(e postPageEnvelope) bool {
		return e.Version == envelopeVersion
	})
	if !ok {
		return postmodels.PostPage{}, false
	}
	if entry.Page.Posts == nil {
		entry.Page.Posts = []postmodels.Post{}
	}
	return entry.Page, true
}

// trimPostPage cuts a cached first page to the requested limit and
// recomputes the totals for that limit; the cache always holds the
// full (max-limit) page.
func trimPostPage(page postmodels.PostPage, limit int) postmodels.PostPage {
	if limit < len(page.Posts) {
		page.Posts = page.Posts[:limit]
	}
	page.Page = 1
	page.TotalPages = totalPages(page.TotalPosts, limit)
	return page
}

func totalPages(total int64, limit int) int {
	if total == 0 {
		return 0
	}
	return int((total + int64(limit) - 1) / int64(limit))
}
