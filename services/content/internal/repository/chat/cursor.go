package chat

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// keysetFilter scopes a descending keyset page: rows strictly after the
// (timeField, _id) boundary, within the given scope (owner or chat).
func keysetFilter(scope bson.M, timeField string, at time.Time, id string) bson.M {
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

// cutPage shapes a limit+1 fetch into one page: the extra row's presence is
// the only has-more signal, and the next cursor mints from the last kept row.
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
