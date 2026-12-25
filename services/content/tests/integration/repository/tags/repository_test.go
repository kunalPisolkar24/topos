package repository_test

import (
	"errors"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	tagmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/tags"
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
	dbClient := support.ConnectMongo(t, testDatabase)
	repo, err := repository.New(support.TestContext(t), dbClient.Database(), observability.NullTelemetry{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return repo
}

func TestNewEnsuresTagIndexes(t *testing.T) {
	newRepository(t)

	if names := support.IndexNames(t, testDatabase, "tags"); !names["name_unique"] {
		t.Errorf("tags indexes = %v, want the unique name index", names)
	}
}

func TestCreateOrFindCreatesAndReuses(t *testing.T) {
	repo := newRepository(t)

	first, err := repo.CreateOrFind(support.TestContext(t), "  golang  ")
	if err != nil {
		t.Fatalf("CreateOrFind: %v", err)
	}
	if first.ID == "" {
		t.Error("tag id is empty, want a server-generated id")
	}
	if first.Name != "golang" {
		t.Errorf("tag name = %q, want the trimmed %q", first.Name, "golang")
	}

	second, err := repo.CreateOrFind(support.TestContext(t), "golang")
	if err != nil {
		t.Fatalf("CreateOrFind again: %v", err)
	}
	if second.ID != first.ID {
		t.Errorf("second tag id = %q, want the existing %q", second.ID, first.ID)
	}

	count, err := support.ConnectMongo(t, testDatabase).Database().Collection("tags").
		CountDocuments(support.TestContext(t), bson.M{"name": "golang"})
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
			_, err := repo.CreateOrFind(support.TestContext(t), tag)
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
		if _, err := repo.CreateOrFind(support.TestContext(t), name); err != nil {
			t.Fatalf("CreateOrFind(%q): %v", name, err)
		}
	}

	page, err := repo.Tags(support.TestContext(t), tagrepo.SearchInput{Query: "SEARCHTEST-G"})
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
		if _, err := repo.CreateOrFind(support.TestContext(t), name); err != nil {
			t.Fatalf("CreateOrFind(%q): %v", name, err)
		}
	}

	first, err := repo.Tags(support.TestContext(t), tagrepo.SearchInput{Query: "pagetest-", Limit: 2})
	if err != nil {
		t.Fatalf("Tags first page: %v", err)
	}
	if len(first.Tags) != 2 || first.NextCursor == "" {
		t.Fatalf("first page = %+v, want 2 tags and a next cursor", first)
	}
	if first.Tags[0].Name != "pagetest-alpha" || first.Tags[1].Name != "pagetest-bravo" {
		t.Errorf("first page = %v, want alpha then bravo", first.Tags)
	}

	second, err := repo.Tags(support.TestContext(t), tagrepo.SearchInput{Query: "pagetest-", Cursor: first.NextCursor, Limit: 2})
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

	_, err := repo.Tags(support.TestContext(t), tagrepo.SearchInput{Cursor: "not-a-cursor!!"})
	if !errors.Is(err, models.ErrInvalidCursor) {
		t.Fatalf("Tags err = %v, want ErrInvalidCursor", err)
	}
}

func TestTagsClampsAnOversizedLimit(t *testing.T) {
	repo := newRepository(t)

	page, err := repo.Tags(support.TestContext(t), tagrepo.SearchInput{Query: "clamptest-", Limit: 99999})
	if err != nil {
		t.Fatalf("Tags oversized limit: %v", err)
	}
	if page.Tags == nil {
		t.Error("Tags = nil page, want an empty page under the clamp")
	}
}
