package posts

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	driver "go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	postmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/posts"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/content/internal/repository/utils"
)

func (r *PostStore) Create(ctx context.Context, post postmodels.Post) (postmodels.Post, error) {
	return utils.Recorded(r.telemetry, observability.DatastoreOperationCreatePost, func() (postmodels.Post, error) {
		return r.create(ctx, post)
	})
}

func (r *PostStore) create(ctx context.Context, post postmodels.Post) (postmodels.Post, error) {
	if post.ID == "" {
		post.ID = uuid.NewString()
	}
	if post.CreatedAt.IsZero() {
		post.CreatedAt = time.Now()
	}
	post.CreatedAt = utils.Stamp(post.CreatedAt)
	if post.UpdatedAt.IsZero() {
		post.UpdatedAt = post.CreatedAt
	}
	post.UpdatedAt = utils.Stamp(post.UpdatedAt)
	if post.Tags == nil {
		post.Tags = []string{}
	}

	if _, err := r.posts.InsertOne(ctx, post); err != nil {
		if driver.IsDuplicateKeyError(err) {
			return postmodels.Post{}, models.ErrConflict
		}
		return postmodels.Post{}, utils.Wrap("create post", err)
	}
	return post, nil
}

func (r *PostStore) Post(ctx context.Context, id string) (postmodels.Post, error) {
	return utils.Recorded(r.telemetry, observability.DatastoreOperationPost, func() (postmodels.Post, error) {
		return r.findOne(ctx, bson.M{"_id": id})
	})
}

func (r *PostStore) PostBySlug(ctx context.Context, slug string) (postmodels.Post, error) {
	return utils.Recorded(r.telemetry, observability.DatastoreOperationPostBySlug, func() (postmodels.Post, error) {
		return r.findOne(ctx, bson.M{"slug": slug})
	})
}

func (r *PostStore) findOne(ctx context.Context, filter bson.M) (postmodels.Post, error) {
	var post postmodels.Post
	if err := r.posts.FindOne(ctx, filter).Decode(&post); err != nil {
		return postmodels.Post{}, utils.WrapNotFound("post", err)
	}
	return post, nil
}

func (r *PostStore) Update(ctx context.Context, authorID, id string, in UpdateInput) (postmodels.Post, error) {
	return utils.Recorded(r.telemetry, observability.DatastoreOperationUpdatePost, func() (postmodels.Post, error) {
		return r.update(ctx, authorID, id, in)
	})
}

func (r *PostStore) update(ctx context.Context, authorID, id string, in UpdateInput) (postmodels.Post, error) {
	set := bson.M{"updated_at": utils.Stamp(time.Now())}
	if in.Title != nil {
		set["title"] = *in.Title
	}
	if in.Body != nil {
		set["body"] = *in.Body
	}
	if in.Slug != nil {
		set["slug"] = *in.Slug
	}
	if in.ImageURL != nil {
		set["image_url"] = *in.ImageURL
	}
	if in.Tags != nil {
		set["tags"] = in.Tags
	}
	if in.Summary != nil {
		set["summary"] = *in.Summary
	}
	if in.SummaryStatus != nil {
		set["summary_status"] = *in.SummaryStatus
	}

	var post postmodels.Post
	err := r.posts.FindOneAndUpdate(ctx,
		authoredPostFilter(authorID, id),
		bson.M{"$set": set},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&post)
	if err != nil {
		if driver.IsDuplicateKeyError(err) {
			return postmodels.Post{}, models.ErrConflict
		}
		return postmodels.Post{}, utils.WrapNotFound("update post", err)
	}
	return post, nil
}

func (r *PostStore) SetSummary(ctx context.Context, id string, in SetSummaryInput) (bool, error) {
	return utils.Recorded(r.telemetry, observability.DatastoreOperationSetPostSummary, func() (bool, error) {
		return r.setSummary(ctx, id, in)
	})
}

func (r *PostStore) setSummary(ctx context.Context, id string, in SetSummaryInput) (bool, error) {
	summary := strings.TrimSpace(in.Summary)
	if summary == "" {
		return false, &postmodels.ValidationError{Field: "summary", Reason: "must not be empty"}
	}
	if in.BaseUpdatedAt.IsZero() {
		return false, &postmodels.ValidationError{Field: "base_updated_at", Reason: "must not be zero"}
	}
	var updated postmodels.Post
	err := r.posts.FindOneAndUpdate(ctx, bson.M{
		"_id":            id,
		"summary_status": string(postmodels.SummaryStatusPending),
		"updated_at":     utils.Stamp(in.BaseUpdatedAt),
	}, bson.M{"$set": bson.M{
		"summary":        summary,
		"summary_status": string(postmodels.SummaryStatusCompleted),
	}}, options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&updated)
	if err == nil {
		return true, nil
	}
	if !errors.Is(err, driver.ErrNoDocuments) {
		return false, utils.Wrap("set post summary", err)
	}
	stored, readErr := r.findOne(ctx, bson.M{"_id": id})
	if readErr != nil {
		return false, readErr
	}
	if stored.SummaryStatus == postmodels.SummaryStatusCompleted || stored.SummaryStatus == postmodels.SummaryStatusFailed {
		return false, nil
	}
	return false, fmt.Errorf("%w: stale summary base for post %s", models.ErrConflict, id)
}

func (r *PostStore) MarkSummaryFailed(ctx context.Context, id string, in MarkSummaryFailedInput) (bool, error) {
	return utils.Recorded(r.telemetry, observability.DatastoreOperationMarkPostSummaryFailed, func() (bool, error) {
		return r.markSummaryFailed(ctx, id, in)
	})
}

func (r *PostStore) markSummaryFailed(ctx context.Context, id string, in MarkSummaryFailedInput) (bool, error) {
	if in.BaseUpdatedAt.IsZero() {
		return false, &postmodels.ValidationError{Field: "base_updated_at", Reason: "must not be zero"}
	}
	var updated postmodels.Post
	err := r.posts.FindOneAndUpdate(ctx, bson.M{
		"_id":            id,
		"summary_status": string(postmodels.SummaryStatusPending),
		"updated_at":     utils.Stamp(in.BaseUpdatedAt),
	}, bson.M{"$set": bson.M{
		"summary_status": string(postmodels.SummaryStatusFailed),
	}}, options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&updated)
	if err == nil {
		return true, nil
	}
	if !errors.Is(err, driver.ErrNoDocuments) {
		return false, utils.Wrap("mark post summary failed", err)
	}
	stored, readErr := r.findOne(ctx, bson.M{"_id": id})
	if readErr != nil {
		return false, readErr
	}
	if stored.SummaryStatus == postmodels.SummaryStatusCompleted || stored.SummaryStatus == postmodels.SummaryStatusFailed {
		return false, nil
	}
	return false, fmt.Errorf("%w: stale summary base for post %s", models.ErrConflict, id)
}

func (r *PostStore) Delete(ctx context.Context, authorID, id string) error {
	_, err := utils.Recorded(r.telemetry, observability.DatastoreOperationDeletePost, func() (struct{}, error) {
		return struct{}{}, r.delete(ctx, authorID, id)
	})
	return err
}

func (r *PostStore) delete(ctx context.Context, authorID, id string) error {
	res, err := r.posts.DeleteOne(ctx, authoredPostFilter(authorID, id))
	if err != nil {
		return utils.Wrap("delete post", err)
	}
	if res.DeletedCount == 0 {
		return models.ErrNotFound
	}
	return nil
}

func authoredPostFilter(authorID, id string) bson.M {
	return bson.M{"_id": id, "author_id": authorID}
}

func (r *PostStore) Posts(ctx context.Context, in ListInput) (postmodels.PostPage, error) {
	return utils.Recorded(r.telemetry, observability.DatastoreOperationPosts, func() (postmodels.PostPage, error) {
		return r.list(ctx, bson.M{}, in.Page, in.Limit)
	})
}

func (r *PostStore) PostsByAuthor(ctx context.Context, in AuthorInput) (postmodels.PostPage, error) {
	return utils.Recorded(r.telemetry, observability.DatastoreOperationPosts, func() (postmodels.PostPage, error) {
		return r.list(ctx, bson.M{"author_id": in.AuthorID}, in.Page, in.Limit)
	})
}

func (r *PostStore) PostsByTag(ctx context.Context, in TagInput) (postmodels.PostPage, error) {
	return utils.Recorded(r.telemetry, observability.DatastoreOperationPosts, func() (postmodels.PostPage, error) {
		return r.list(ctx, bson.M{"tags": in.Tag}, in.Page, in.Limit)
	})
}

func (r *PostStore) list(ctx context.Context, filter bson.M, page, limit int) (postmodels.PostPage, error) {
	page, limit = postmodels.NormalizePage(page, limit)

	total, err := r.posts.CountDocuments(ctx, filter)
	if err != nil {
		return postmodels.PostPage{}, utils.Wrap("count posts", err)
	}

	cursor, err := r.posts.Find(ctx, filter, options.Find().
		SetSort(bson.D{{Key: "created_at", Value: -1}, {Key: "_id", Value: -1}}).
		SetSkip(int64((page-1)*limit)).
		SetLimit(int64(limit)))
	if err != nil {
		return postmodels.PostPage{}, utils.Wrap("posts", err)
	}
	defer func() { _ = cursor.Close(ctx) }()

	posts := make([]postmodels.Post, 0, limit)
	if err := cursor.All(ctx, &posts); err != nil {
		return postmodels.PostPage{}, utils.Wrap("posts", err)
	}

	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(limit) - 1) / int64(limit))
	}
	return postmodels.PostPage{
		Posts:      posts,
		TotalPages: totalPages,
		TotalPosts: total,
		Page:       page,
	}, nil
}

func (r *PostStore) PostsByIDs(ctx context.Context, ids []string) ([]postmodels.Post, error) {
	return utils.Recorded(r.telemetry, observability.DatastoreOperationPostsByIDs, func() ([]postmodels.Post, error) {
		return r.postsByIDs(ctx, ids)
	})
}

func (r *PostStore) postsByIDs(ctx context.Context, ids []string) ([]postmodels.Post, error) {
	if len(ids) > maxIDsPerQuery {
		return nil, fmt.Errorf("repository: posts by ids: too many ids (%d), max %d", len(ids), maxIDsPerQuery)
	}

	cursor, err := r.posts.Find(ctx, bson.M{"_id": bson.M{"$in": ids}})
	if err != nil {
		return nil, utils.Wrap("posts by ids", err)
	}
	defer func() { _ = cursor.Close(ctx) }()

	posts := make([]postmodels.Post, 0, len(ids))
	if err := cursor.All(ctx, &posts); err != nil {
		return nil, utils.Wrap("posts by ids", err)
	}
	return posts, nil
}
