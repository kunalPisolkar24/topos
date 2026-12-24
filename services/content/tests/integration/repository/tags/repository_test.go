package repository_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	driver "go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	tagmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/tags"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/db"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/content/internal/repository"
	tagrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/tags"
	"github.com/kunalPisolkar24/topos/services/content/tests/integration/support"
)

const testDatabase = "content_db_test"

func TestMain(m *testing.M) {
	support.Main(m)
}

func newRepository(t *testing.T) *repository.Mongo {
	t.Helper()
	dbClient := connectContainer(t)
	repo, err := repository.New(testContext(t), dbClient.Database(), observability.NullTelemetry{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return repo
}

func testContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func connectContainer(t *testing.T) *db.Client {
	t.Helper()
	uri := support.Mongo(t).URI
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	client, err := db.Connect(ctx, uri, testDatabase, db.PoolConfig{})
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

func indexNames(t *testing.T, collection string) map[string]bool {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	inspector, err := driver.Connect(options.Client().
		ApplyURI(support.Mongo(t).URI).
		SetConnectTimeout(5 * time.Second).
		SetServerSelectionTimeout(5 * time.Second))
	if err != nil {
		t.Fatalf("inspector connect: %v", err)
	}
	defer func() {
		disCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = inspector.Disconnect(disCtx)
	}()

	cursor, err := inspector.Database(testDatabase).Collection(collection).Indexes().List(ctx)
	if err != nil {
		t.Fatalf("list indexes on %s: %v", collection, err)
	}
	defer cursor.Close(ctx)

	names := make(map[string]bool)
	for cursor.Next(ctx) {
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

func TestNewEnsuresTagIndexes(t *testing.T) {
	newRepository(t)

	if names := indexNames(t, "tags"); !names["name_unique"] {
		t.Errorf("tags indexes = %v, want the unique name index", names)
	}
}

func TestCreateOrFindCreatesAndReuses(t *testing.T) {
	repo := newRepository(t)

	first, err := repo.CreateOrFind(testContext(t), "  golang  ")
	if err != nil {
		t.Fatalf("CreateOrFind: %v", err)
	}
	if first.ID == "" {
		t.Error("tag id is empty, want a server-generated id")
	}
	if first.Name != "golang" {
		t.Errorf("tag name = %q, want the trimmed %q", first.Name, "golang")
	}

	second, err := repo.CreateOrFind(testContext(t), "golang")
	if err != nil {
		t.Fatalf("CreateOrFind again: %v", err)
	}
	if second.ID != first.ID {
		t.Errorf("second tag id = %q, want the existing %q", second.ID, first.ID)
	}

	count, err := connectContainer(t).Database().Collection("tags").
		CountDocuments(testContext(t), bson.M{"name": "golang"})
	if err != nil {
		t.Fatalf("CountDocuments: %v", err)
	}
	if count != 1 {
		t.Errorf("golang documents = %d, want exactly 1", count)
	}
}

func TestCreateOrFindRejectsInvalidNames(t *testing.T) {
	repo := newRepository(t)

	for name, tag := range map[string]string{
		"empty":      "",
		"whitespace": "   ",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := repo.CreateOrFind(testContext(t), tag)
			var validationErr *tagmodels.ValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("CreateOrFind(%q) err = %v, want a validation error", tag, err)
			}
		})
	}
}

func TestTagsSearchesCaseInsensitively(t *testing.T) {
	repo := newRepository(t)
	for _, name := range []string{"searchtest-golang", "searchtest-graphql", "searchtest-mongo"} {
		if _, err := repo.CreateOrFind(testContext(t), name); err != nil {
			t.Fatalf("CreateOrFind(%q): %v", name, err)
		}
	}

	page, err := repo.Tags(testContext(t), tagrepo.SearchInput{Query: "SEARCHTEST-G"})
	if err != nil {
		t.Fatalf("Tags: %v", err)
	}
	if len(page.Tags) != 2 {
		t.Fatalf("page tags = %v, want golang and graphql", page.Tags)
	}
	if page.Tags[0].Name != "searchtest-golang" || page.Tags[1].Name != "searchtest-graphql" {
		t.Errorf("page tags = %v, want ascending golang then graphql", page.Tags)
	}
}

func TestTagsPagesAscendingByCursor(t *testing.T) {
	repo := newRepository(t)
	for _, name := range []string{"pagetest-charlie", "pagetest-alpha", "pagetest-bravo"} {
		if _, err := repo.CreateOrFind(testContext(t), name); err != nil {
			t.Fatalf("CreateOrFind(%q): %v", name, err)
		}
	}

	first, err := repo.Tags(testContext(t), tagrepo.SearchInput{Query: "pagetest-", Limit: 2})
	if err != nil {
		t.Fatalf("Tags first page: %v", err)
	}
	if len(first.Tags) != 2 || first.NextCursor == "" {
		t.Fatalf("first page = %+v, want 2 tags and a next cursor", first)
	}
	if first.Tags[0].Name != "pagetest-alpha" || first.Tags[1].Name != "pagetest-bravo" {
		t.Errorf("first page = %v, want alpha then bravo", first.Tags)
	}

	second, err := repo.Tags(testContext(t), tagrepo.SearchInput{Query: "pagetest-", Cursor: first.NextCursor, Limit: 2})
	if err != nil {
		t.Fatalf("Tags second page: %v", err)
	}
	if len(second.Tags) != 1 || second.Tags[0].Name != "pagetest-charlie" {
		t.Errorf("second page = %v, want charlie alone", second.Tags)
	}
	if second.NextCursor != "" {
		t.Errorf("second page cursor = %q, want empty at the end", second.NextCursor)
	}
}

func TestTagsRejectsAnInvalidCursor(t *testing.T) {
	repo := newRepository(t)

	_, err := repo.Tags(testContext(t), tagrepo.SearchInput{Cursor: "not-a-cursor!!"})
	if !errors.Is(err, models.ErrInvalidCursor) {
		t.Fatalf("Tags err = %v, want ErrInvalidCursor", err)
	}
}
