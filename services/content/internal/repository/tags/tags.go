package tags

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	driver "go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	tagmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/tags"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/content/internal/repository/utils"
)

var errConcurrentWrite = errors.New("repository: create or find tag: concurrent write did not settle")

func (r *TagStore) CreateOrFind(ctx context.Context, name string) (tagmodels.Tag, error) {
	return r.recorded(observability.DatastoreOperationCreateTag, func() (tagmodels.Tag, error) {
		return r.createOrFind(ctx, name)
	})
}

func (r *TagStore) createOrFind(ctx context.Context, name string) (tagmodels.Tag, error) {
	name = strings.TrimSpace(name)
	if err := tagmodels.ValidateTagName(name); err != nil {
		return tagmodels.Tag{}, err
	}

	for attempt := 0; attempt < writeAttempts; attempt++ {
		var tag tagmodels.Tag
		err := r.tags.FindOneAndUpdate(ctx,
			bson.M{"name": name},
			bson.M{"$setOnInsert": bson.M{"_id": uuid.NewString(), "name": name}},
			options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After),
		).Decode(&tag)
		if err == nil {
			return tag, nil
		}
		if !driver.IsDuplicateKeyError(err) {
			return tagmodels.Tag{}, utils.Wrap("create or find tag", err)
		}
		// A concurrent insert won the name race; the stored tag is the answer.
		found, findErr := r.findByName(ctx, name)
		if findErr == nil {
			return found, nil
		}
		if !errors.Is(findErr, models.ErrNotFound) {
			return tagmodels.Tag{}, findErr
		}
	}
	return tagmodels.Tag{}, errConcurrentWrite
}

func (r *TagStore) findByName(ctx context.Context, name string) (tagmodels.Tag, error) {
	var tag tagmodels.Tag
	err := r.tags.FindOne(ctx, bson.M{"name": name}).Decode(&tag)
	if err != nil {
		return tagmodels.Tag{}, utils.WrapNotFound("tag", err)
	}
	return tag, nil
}

func (r *TagStore) Tags(ctx context.Context, in SearchInput) (tagmodels.TagPage, error) {
	return r.recorded(observability.DatastoreOperationTags, func() (tagmodels.TagPage, error) {
		return r.search(ctx, in)
	})
}

func (r *TagStore) search(ctx context.Context, in SearchInput) (tagmodels.TagPage, error) {
	// The service clamps user limits to MaxTagsLimit; the +1 ceiling admits its cache-fill fetch.
	limit := in.Limit
	if limit <= 0 {
		limit = tagmodels.DefaultTagsLimit
	}
	if limit > tagmodels.MaxTagsLimit+1 {
		limit = tagmodels.MaxTagsLimit + 1
	}

	filter := bson.M{}
	if query := strings.TrimSpace(in.Query); query != "" {
		filter["name"] = bson.M{"$regex": regexp.QuoteMeta(query), "$options": "i"}
	}
	if in.Cursor != "" {
		key, err := tagmodels.DecodeCursor(in.Cursor)
		if err != nil {
			return tagmodels.TagPage{}, models.ErrInvalidCursor
		}
		filter["$or"] = bson.A{
			bson.M{"name": bson.M{"$gt": key.Name}},
			bson.M{"name": key.Name, "_id": bson.M{"$gt": key.ID}},
		}
	}

	cursor, err := r.tags.Find(ctx, filter, options.Find().
		SetSort(bson.D{{Key: "name", Value: 1}, {Key: "_id", Value: 1}}).
		SetLimit(int64(limit)+1))
	if err != nil {
		return tagmodels.TagPage{}, utils.Wrap("tags", err)
	}
	defer cursor.Close(ctx)

	items := make([]tagmodels.Tag, 0, limit)
	if err := cursor.All(ctx, &items); err != nil {
		return tagmodels.TagPage{}, utils.Wrap("tags", err)
	}
	if len(items) <= limit {
		return tagmodels.TagPage{Tags: items}, nil
	}
	page := items[:limit]
	next, err := tagmodels.EncodeCursor(page[len(page)-1].Name, page[len(page)-1].ID)
	if err != nil {
		return tagmodels.TagPage{}, err
	}
	return tagmodels.TagPage{Tags: page, NextCursor: next}, nil
}
