package support

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	mongodriver "go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/kunalPisolkar24/topos/services/content/internal/platform/db"
)

// TestContext is the per-call deadline repository tests run under.
func TestContext(t testing.TB) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	return ctx
}

// ConnectMongo dials the shared Mongo fixture as the service would and
// registers its disconnect for test cleanup.
func ConnectMongo(t testing.TB, database string) *db.Client {
	t.Helper()
	uri := Mongo(t).URI
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	client, err := db.Connect(ctx, uri, database, db.PoolConfig{})
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	t.Cleanup(func() {
		disCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = client.Disconnect(disCtx)
	})
	return client
}

// IndexNames lists the index names on one collection.
func IndexNames(t testing.TB, database, collection string) map[string]bool {
	t.Helper()
	cursor := listIndexes(t, database, collection)
	defer cursor.Close(context.Background())

	names := make(map[string]bool)
	for cursor.Next(context.Background()) {
		var spec struct {
			Name string `bson:"name"`
		}
		if err := cursor.Decode(&spec); err != nil {
			t.Fatalf("decode index spec: %v", err)
		}
		names[spec.Name] = true
	}
	if err := cursor.Err(); err != nil {
		t.Fatalf("iterate indexes on %s: %v", collection, err)
	}
	return names
}

// IndexKeys lists the key-order signatures of one collection's indexes,
// e.g. "user_id:1,updated_at:-1,_id:-1".
func IndexKeys(t testing.TB, database, collection string) map[string]bool {
	t.Helper()
	cursor := listIndexes(t, database, collection)
	defer cursor.Close(context.Background())

	keys := make(map[string]bool)
	for cursor.Next(context.Background()) {
		var spec bson.D
		if err := cursor.Decode(&spec); err != nil {
			t.Fatalf("decode index spec: %v", err)
		}
		for _, el := range spec {
			if el.Key != "key" {
				continue
			}
			if doc, ok := el.Value.(bson.D); ok {
				keys[keysSignature(doc)] = true
			}
		}
	}
	if err := cursor.Err(); err != nil {
		t.Fatalf("iterate indexes on %s: %v", collection, err)
	}
	return keys
}

func listIndexes(t testing.TB, database, collection string) *mongodriver.Cursor {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	inspector, err := mongodriver.Connect(options.Client().
		ApplyURI(Mongo(t).URI).
		SetConnectTimeout(5 * time.Second).
		SetServerSelectionTimeout(5 * time.Second))
	if err != nil {
		t.Fatalf("inspector connect: %v", err)
	}
	t.Cleanup(func() {
		disCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = inspector.Disconnect(disCtx)
	})

	cursor, err := inspector.Database(database).Collection(collection).Indexes().List(ctx)
	if err != nil {
		t.Fatalf("list indexes on %s: %v", collection, err)
	}
	t.Cleanup(func() { _ = cursor.Close(context.Background()) })
	return cursor
}

func keysSignature(keys bson.D) string {
	parts := make([]string, 0, len(keys))
	for _, el := range keys {
		parts = append(parts, fmt.Sprintf("%s:%v", el.Key, el.Value))
	}
	return strings.Join(parts, ",")
}
