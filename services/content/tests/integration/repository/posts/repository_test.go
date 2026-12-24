package repository_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	driver "go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	postmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/posts"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/db"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/content/internal/repository"
	postrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/posts"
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

func author() string {
	return "author-" + uuid.NewString()
}

func strPtr(value string) *string {
	return &value
}

// newPost builds a post with a unique slug so tests sharing one
// database never collide on the unique index.
func newPost(authorID, title string) postmodels.Post {
	return postmodels.Post{
		Title:         title,
		Body:          "body of " + title,
		Slug:          fmt.Sprintf("%s-%s", title, uuid.NewString()[:8]),
		AuthorID:      authorID,
		Tags:          []string{"golang"},
		SummaryStatus: postmodels.SummaryStatusPending,
	}
}

func createPost(t *testing.T, repo *repository.Mongo, post postmodels.Post) postmodels.Post {
	t.Helper()
	created, err := repo.Create(testContext(t), post)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	return created
}

func assertErrorIs(t *testing.T, err error, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Fatalf("err = %v, want %v", err, target)
	}
}

func TestNewEnsuresPostIndexes(t *testing.T) {
	newRepository(t)

	names := indexNames(t, "posts")
	for _, want := range []string{"slug_unique", "author_id_created_at", "tags_created_at", "created_at_desc"} {
		if !names[want] {
			t.Errorf("posts indexes = %v, want %q present", names, want)
		}
	}
}

func TestCreateStoresPost(t *testing.T) {
	repo := newRepository(t)
	post := newPost(author(), "first-post")
	post.Tags = nil

	created := createPost(t, repo, post)
	if created.ID == "" {
		t.Error("post id is empty, want a server-generated id")
	}
	if created.CreatedAt.IsZero() || created.UpdatedAt.IsZero() {
		t.Errorf("timestamps = %v/%v, want both set", created.CreatedAt, created.UpdatedAt)
	}
	if created.Tags == nil {
		t.Error("tags = nil, want an empty slice stored")
	}

	byID, err := repo.Post(testContext(t), created.ID)
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	if byID.Slug != post.Slug || byID.Title != post.Title {
		t.Errorf("stored post = %+v, want slug %q and title %q", byID, post.Slug, post.Title)
	}

	bySlug, err := repo.PostBySlug(testContext(t), post.Slug)
	if err != nil {
		t.Fatalf("PostBySlug: %v", err)
	}
	if bySlug.ID != created.ID {
		t.Errorf("PostBySlug id = %q, want %q", bySlug.ID, created.ID)
	}

	_, err = repo.Post(testContext(t), "missing-"+uuid.NewString())
	assertErrorIs(t, err, models.ErrNotFound)
	_, err = repo.PostBySlug(testContext(t), "missing-"+uuid.NewString())
	assertErrorIs(t, err, models.ErrNotFound)
}

func TestCreateRejectsDuplicateSlug(t *testing.T) {
	repo := newRepository(t)
	post := newPost(author(), "slug-owner")
	createPost(t, repo, post)

	dupe := newPost(author(), "slug-dupe")
	dupe.Slug = post.Slug
	_, err := repo.Create(testContext(t), dupe)
	assertErrorIs(t, err, models.ErrConflict)
}

func TestUpdateAppliesPartialFieldsForAuthor(t *testing.T) {
	repo := newRepository(t)
	owner := author()
	created := createPost(t, repo, newPost(owner, "before-edit"))

	updated, err := repo.Update(testContext(t), owner, created.ID, postrepo.UpdateInput{
		Title: strPtr("after-edit"),
		Tags:  []string{"graphql", "mongo"},
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Title != "after-edit" {
		t.Errorf("title = %q, want the edited title", updated.Title)
	}
	if len(updated.Tags) != 2 || updated.Tags[0] != "graphql" {
		t.Errorf("tags = %v, want the replacement tags", updated.Tags)
	}
	if updated.Body != created.Body {
		t.Errorf("body = %q, want the untouched %q", updated.Body, created.Body)
	}
	if updated.UpdatedAt.Before(created.UpdatedAt) {
		t.Errorf("updated_at = %v, want no earlier than %v", updated.UpdatedAt, created.UpdatedAt)
	}
}

func TestUpdateRejectsAnotherAuthor(t *testing.T) {
	repo := newRepository(t)
	created := createPost(t, repo, newPost(author(), "someone-elses"))

	_, err := repo.Update(testContext(t), author(), created.ID, postrepo.UpdateInput{
		Title: strPtr("hijacked"),
	})
	assertErrorIs(t, err, models.ErrNotFound)

	stored, err := repo.Post(testContext(t), created.ID)
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	if stored.Title != created.Title {
		t.Errorf("title = %q, want the untouched %q", stored.Title, created.Title)
	}
}

func TestUpdateRejectsSlugCollision(t *testing.T) {
	repo := newRepository(t)
	owner := author()
	first := createPost(t, repo, newPost(owner, "slug-first"))
	second := createPost(t, repo, newPost(owner, "slug-second"))

	_, err := repo.Update(testContext(t), owner, second.ID, postrepo.UpdateInput{
		Slug: strPtr(first.Slug),
	})
	assertErrorIs(t, err, models.ErrConflict)
}

func TestDeleteIsAuthorScoped(t *testing.T) {
	repo := newRepository(t)
	owner := author()
	created := createPost(t, repo, newPost(owner, "delete-me"))

	assertErrorIs(t, repo.Delete(testContext(t), author(), created.ID), models.ErrNotFound)
	if _, err := repo.Post(testContext(t), created.ID); err != nil {
		t.Fatalf("Post after another author's delete: %v", err)
	}

	if err := repo.Delete(testContext(t), owner, created.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	_, err := repo.Post(testContext(t), created.ID)
	assertErrorIs(t, err, models.ErrNotFound)
	assertErrorIs(t, repo.Delete(testContext(t), owner, created.ID), models.ErrNotFound)
}

func TestPostsByAuthorPagesWithTotals(t *testing.T) {
	repo := newRepository(t)
	owner := author()
	base := time.Now().Add(-time.Hour).Truncate(time.Second)

	created := make([]postmodels.Post, 0, 5)
	for i := 0; i < 5; i++ {
		post := newPost(owner, fmt.Sprintf("page-post-%d", i))
		post.CreatedAt = base.Add(time.Duration(i) * time.Minute)
		post.UpdatedAt = post.CreatedAt
		created = append(created, createPost(t, repo, post))
	}
	// Another author's post must not leak into the totals.
	createPost(t, repo, newPost(author(), "other-author-post"))

	first, err := repo.PostsByAuthor(testContext(t), postrepo.AuthorInput{AuthorID: owner, Page: 1, Limit: 2})
	if err != nil {
		t.Fatalf("PostsByAuthor first page: %v", err)
	}
	if first.TotalPosts != 5 || first.TotalPages != 3 || first.Page != 1 {
		t.Errorf("first page totals = %+v, want total 5 over 3 pages at page 1", first)
	}
	if len(first.Posts) != 2 {
		t.Fatalf("first page posts = %d, want 2", len(first.Posts))
	}
	if first.Posts[0].ID != created[4].ID || first.Posts[1].ID != created[3].ID {
		t.Errorf("first page order = %q, %q, want newest first", first.Posts[0].ID, first.Posts[1].ID)
	}

	last, err := repo.PostsByAuthor(testContext(t), postrepo.AuthorInput{AuthorID: owner, Page: 3, Limit: 2})
	if err != nil {
		t.Fatalf("PostsByAuthor last page: %v", err)
	}
	if len(last.Posts) != 1 || last.Posts[0].ID != created[0].ID {
		t.Errorf("last page = %+v, want the oldest post alone", last.Posts)
	}

	past, err := repo.PostsByAuthor(testContext(t), postrepo.AuthorInput{AuthorID: owner, Page: 4, Limit: 2})
	if err != nil {
		t.Fatalf("PostsByAuthor past the end: %v", err)
	}
	if len(past.Posts) != 0 || past.TotalPosts != 5 || past.TotalPages != 3 {
		t.Errorf("past-end page = %+v, want empty posts with totals intact", past)
	}
}

func TestPostsByTagAndLatest(t *testing.T) {
	repo := newRepository(t)
	owner := author()

	tagged := newPost(owner, "tagged-post")
	tagged.Tags = []string{"tagtest-unique"}
	createPost(t, repo, tagged)
	createPost(t, repo, newPost(owner, "untagged-post"))

	byTag, err := repo.PostsByTag(testContext(t), postrepo.TagInput{Tag: "tagtest-unique", Page: 1, Limit: 10})
	if err != nil {
		t.Fatalf("PostsByTag: %v", err)
	}
	if byTag.TotalPosts != 1 || len(byTag.Posts) != 1 || byTag.Posts[0].Slug != tagged.Slug {
		t.Errorf("by-tag page = %+v, want the tagged post alone", byTag)
	}

	latest, err := repo.Posts(testContext(t), postrepo.ListInput{Page: 0, Limit: 0})
	if err != nil {
		t.Fatalf("Posts: %v", err)
	}
	if latest.Page != 1 || latest.TotalPosts < 2 {
		t.Errorf("latest page = page %d total %d, want page 1 with both posts counted", latest.Page, latest.TotalPosts)
	}
}

func TestPostsByIDs(t *testing.T) {
	repo := newRepository(t)
	owner := author()
	first := createPost(t, repo, newPost(owner, "batch-first"))
	second := createPost(t, repo, newPost(owner, "batch-second"))

	found, err := repo.PostsByIDs(testContext(t), []string{first.ID, "missing-" + uuid.NewString(), second.ID})
	if err != nil {
		t.Fatalf("PostsByIDs: %v", err)
	}
	if len(found) != 2 {
		t.Fatalf("PostsByIDs found %d posts, want the 2 that exist", len(found))
	}
	ids := map[string]bool{found[0].ID: true, found[1].ID: true}
	if !ids[first.ID] || !ids[second.ID] {
		t.Errorf("PostsByIDs = %v, want both created ids", ids)
	}

	over := make([]string, 101)
	for i := range over {
		over[i] = fmt.Sprintf("id-%d", i)
	}
	if _, err := repo.PostsByIDs(testContext(t), over); err == nil {
		t.Error("PostsByIDs over the cap = nil error, want a failure")
	}
}
