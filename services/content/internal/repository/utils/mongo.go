package utils

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	driver "go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func EnsureIndexes(ctx context.Context, database *driver.Database, collection string, indexes []driver.IndexModel) error {
	if _, err := database.Collection(collection).Indexes().CreateMany(ctx, indexes); err != nil {
		return fmt.Errorf("%s: %w", collection, err)
	}
	return nil
}

func KeysetFilter(scope bson.M, timeField string, at time.Time, id string) bson.M {
	filter := make(bson.M, len(scope)+1)
	for key, value := range scope {
		filter[key] = value
	}
	filter["$or"] = bson.A{
		bson.M{timeField: bson.M{"$lt": at}},
		bson.M{timeField: at, "_id": bson.M{"$lt": id}},
	}
	return filter
}

func FindPage[T any](ctx context.Context, coll *driver.Collection, filter bson.M, sortField string, limit int, op string, mint func(T) (string, error)) ([]T, string, error) {
	return FindPageSorted(ctx, coll, filter,
		bson.D{{Key: sortField, Value: -1}, {Key: "_id", Value: -1}}, limit, op, mint)
}

func FindPageSorted[T any](ctx context.Context, coll *driver.Collection, filter bson.M, sort bson.D, limit int, op string, mint func(T) (string, error)) ([]T, string, error) {
	find, err := coll.Find(ctx, filter, options.Find().
		SetSort(sort).
		SetLimit(int64(limit)+1))
	if err != nil {
		return nil, "", Wrap(op, err)
	}
	defer func() { _ = find.Close(ctx) }()

	items := make([]T, 0, limit)
	if err := find.All(ctx, &items); err != nil {
		return nil, "", Wrap(op, err)
	}
	return cutPage(items, limit, mint)
}

func cutPage[T any](items []T, limit int, mint func(T) (string, error)) ([]T, string, error) {
	if len(items) <= limit {
		return items, "", nil
	}
	page := items[:limit]
	next, err := mint(page[len(page)-1])
	if err != nil {
		return nil, "", err
	}
	return page, next, nil
}
