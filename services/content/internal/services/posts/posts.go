package posts

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	eventmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/events"
	postmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/posts"
	tagmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/tags"
	postsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/posts"
)

func (s *postService) CreatePost(ctx context.Context, authorID string, in CreatePostInput) (postmodels.Post, error) {
	title, err := postmodels.NormalizeTitle(in.Title)
	if err != nil {
		return postmodels.Post{}, err
	}
	body, err := postmodels.NormalizeBody(in.Body)
	if err != nil {
		return postmodels.Post{}, err
	}
	tags, err := tagmodels.NormalizeTags(in.Tags)
	if err != nil {
		return postmodels.Post{}, err
	}

	summary := ""
	if in.Summary != nil {
		summary = strings.TrimSpace(*in.Summary)
	}
	post := postmodels.Post{
		Title:         title,
		Body:          body,
		ImageURL:      in.ImageURL,
		AuthorID:      authorID,
		Tags:          tags,
		Summary:       summary,
		SummaryStatus: postmodels.SummaryStatusFor(summary),
	}

	var lastErr error
	for attempt := 0; attempt < maxSlugAttempts; attempt++ {
		// A fresh timestamp per attempt regenerates the slug, so a
		// collision never fails identically twice. The post and its
		// post.created event commit together; a slug conflict aborts
		// the attempt (event included) and the loop retries.
		post.Slug = postmodels.GenerateSlug(title, s.clock())
		var created postmodels.Post
		err := s.tx.WithTransaction(ctx, func(txCtx context.Context) error {
			stored, err := s.posts.Create(txCtx, post)
			if err != nil {
				return err
			}
			created = stored
			return s.appendPostEvent(txCtx, eventmodels.EventTypePostCreated, stored)
		})
		if err == nil {
			s.ensureTags(ctx, created.Tags)
			return created, nil
		}
		if !errors.Is(err, models.ErrConflict) {
			return postmodels.Post{}, err
		}
		lastErr = err
	}
	return postmodels.Post{}, fmt.Errorf("create post: slug did not settle after %d attempts: %w", maxSlugAttempts, lastErr)
}

// appendPostEvent sequences and appends one post.created/post.updated
// event for the snapshot. It must run on the transaction context, so
// the event and the write it describes settle together.
func (s *postService) appendPostEvent(ctx context.Context, eventType eventmodels.EventType, post postmodels.Post) error {
	seq, err := s.events.NextSeq(ctx, post.ID)
	if err != nil {
		return err
	}
	event, err := eventmodels.NewPostEvent(eventType, post, uuid.NewString(), seq, s.clock())
	if err != nil {
		return err
	}
	_, err = s.events.Append(ctx, event)
	return err
}

// ensureTags registers the post's tags in the tag collection. A failure
// is logged, not fatal: the post's own tags array is the source of
// truth for per-post tagging, and the collection is only a listing index.
func (s *postService) ensureTags(ctx context.Context, tags []string) {
	for _, name := range tags {
		if _, err := s.tags.CreateOrFind(ctx, name); err != nil {
			s.logger.Warn("post service: ensure tag failed", zap.String("tag", name), zap.Error(err))
		}
	}
}

func (s *postService) GetPost(ctx context.Context, id string) (postmodels.Post, error) {
	if err := validateID(id); err != nil {
		return postmodels.Post{}, err
	}
	return s.posts.Post(ctx, id)
}

func (s *postService) GetPostBySlug(ctx context.Context, slug string) (postmodels.Post, error) {
	if strings.TrimSpace(slug) == "" {
		return postmodels.Post{}, &postmodels.ValidationError{Field: "slug", Reason: "must not be empty"}
	}
	return s.posts.PostBySlug(ctx, slug)
}

func (s *postService) GetPostsByIDs(ctx context.Context, ids []string) ([]postmodels.Post, error) {
	unique := make([]string, 0, len(ids))
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if strings.TrimSpace(id) == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	if len(unique) == 0 {
		return []postmodels.Post{}, nil
	}
	return s.posts.PostsByIDs(ctx, unique)
}

func (s *postService) ListPosts(ctx context.Context, in ListPostsInput) (postmodels.PostPage, error) {
	return s.posts.Posts(ctx, postsrepo.ListInput{Page: in.Page, Limit: in.Limit})
}

func (s *postService) ListPostsByAuthor(ctx context.Context, authorID string, in ListPostsInput) (postmodels.PostPage, error) {
	if strings.TrimSpace(authorID) == "" {
		return postmodels.PostPage{}, &postmodels.ValidationError{Field: "author_id", Reason: "must not be empty"}
	}
	return s.posts.PostsByAuthor(ctx, postsrepo.AuthorInput{AuthorID: authorID, Page: in.Page, Limit: in.Limit})
}

func (s *postService) ListPostsByTag(ctx context.Context, tag string, in ListPostsInput) (postmodels.PostPage, error) {
	if err := tagmodels.ValidateTagName(tag); err != nil {
		return postmodels.PostPage{}, err
	}
	return s.posts.PostsByTag(ctx, postsrepo.TagInput{Tag: strings.TrimSpace(tag), Page: in.Page, Limit: in.Limit})
}

func (s *postService) UpdatePost(ctx context.Context, authorID, id string, in UpdatePostInput) (postmodels.Post, error) {
	if err := validateID(id); err != nil {
		return postmodels.Post{}, err
	}
	existing, err := s.posts.Post(ctx, id)
	if err != nil {
		return postmodels.Post{}, err
	}
	if existing.AuthorID != authorID {
		return postmodels.Post{}, models.ErrForbidden
	}

	repoIn := postsrepo.UpdateInput{ImageURL: in.ImageURL}
	stale := false

	if in.Title != nil {
		title, err := postmodels.NormalizeTitle(*in.Title)
		if err != nil {
			return postmodels.Post{}, err
		}
		if title != existing.Title {
			slug := postmodels.GenerateSlug(title, s.clock())
			repoIn.Title = &title
			repoIn.Slug = &slug
			stale = true
		}
	}
	if in.Body != nil {
		body, err := postmodels.NormalizeBody(*in.Body)
		if err != nil {
			return postmodels.Post{}, err
		}
		if body != existing.Body {
			repoIn.Body = &body
			stale = true
		}
	}
	if stale {
		updated := existing
		updated.MarkSummaryStale()
		repoIn.Summary = &updated.Summary
		repoIn.SummaryStatus = &updated.SummaryStatus
	}
	if in.Tags != nil {
		tags, err := tagmodels.NormalizeTags(in.Tags)
		if err != nil {
			return postmodels.Post{}, err
		}
		repoIn.Tags = tags
	}

	var updated postmodels.Post
	err = s.tx.WithTransaction(ctx, func(txCtx context.Context) error {
		stored, err := s.posts.Update(txCtx, authorID, id, repoIn)
		if err != nil {
			return err
		}
		updated = stored
		return s.appendPostEvent(txCtx, eventmodels.EventTypePostUpdated, stored)
	})
	if err != nil {
		return postmodels.Post{}, err
	}
	if in.Tags != nil {
		s.ensureTags(ctx, updated.Tags)
	}
	return updated, nil
}

func (s *postService) DeletePost(ctx context.Context, authorID, id string) error {
	if err := validateID(id); err != nil {
		return err
	}
	existing, err := s.posts.Post(ctx, id)
	if err != nil {
		return err
	}
	if existing.AuthorID != authorID {
		return models.ErrForbidden
	}
	return s.tx.WithTransaction(ctx, func(txCtx context.Context) error {
		if err := s.posts.Delete(txCtx, authorID, id); err != nil {
			return err
		}
		seq, err := s.events.NextSeq(txCtx, id)
		if err != nil {
			return err
		}
		event, err := eventmodels.NewPostDeletedEvent(id, uuid.NewString(), seq, s.clock())
		if err != nil {
			return err
		}
		_, err = s.events.Append(txCtx, event)
		return err
	})
}

// SetSummary applies a generated summary at the recorded base version
// and, when the conditional write applies, appends post.updated
// carrying the settled snapshot in the same transaction. The
// snapshot is the pre-read post with the summary fields replaced:
// SetSummary never bumps updated_at, and the base check guarantees
// no author edit intervened, so the snapshot matches the stored post
// at commit. A no-op redelivery appends nothing.
func (s *postService) SetSummary(ctx context.Context, id string, in SetSummaryInput) (bool, error) {
	if err := validateID(id); err != nil {
		return false, err
	}
	existing, err := s.posts.Post(ctx, id)
	if err != nil {
		return false, err
	}
	snapshot := existing
	snapshot.Summary = strings.TrimSpace(in.Summary)
	snapshot.SummaryStatus = postmodels.SummaryStatusCompleted

	applied := false
	err = s.tx.WithTransaction(ctx, func(txCtx context.Context) error {
		done, err := s.posts.SetSummary(txCtx, id, postsrepo.SetSummaryInput{
			Summary:       in.Summary,
			BaseUpdatedAt: in.BaseUpdatedAt,
		})
		if err != nil {
			return err
		}
		applied = done
		if !done {
			return nil
		}
		return s.appendPostEvent(txCtx, eventmodels.EventTypePostUpdated, snapshot)
	})
	return applied, err
}

func validateID(id string) error {
	if strings.TrimSpace(id) == "" {
		return &postmodels.ValidationError{Field: "id", Reason: "must not be empty"}
	}
	return nil
}
