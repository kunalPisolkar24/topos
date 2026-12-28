package services_test

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	postmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/posts"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/coalescer"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/decorator"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	postsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/posts"
	svccache "github.com/kunalPisolkar24/topos/services/content/internal/services/cache"
)

type fakeCacheStore struct {
	mu   sync.Mutex
	data map[string]any
}

func newFakeCacheStore() *fakeCacheStore {
	return &fakeCacheStore{data: map[string]any{}}
}

func (f *fakeCacheStore) Get(_ context.Context, key string, into any) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	value, ok := f.data[key]
	if !ok {
		return false, nil
	}
	if !assignCachedValue(reflect.ValueOf(into).Elem(), value) {
		return false, nil
	}
	return true, nil
}

func assignCachedValue(target reflect.Value, stored any) bool {
	source := reflect.ValueOf(stored)
	if source.Type() == target.Type() {
		target.Set(source)
		return true
	}
	if target.Kind() != reflect.Struct || source.Kind() != reflect.Struct {
		return false
	}
	for i := 0; i < target.NumField(); i++ {
		field := target.Type().Field(i)
		if !field.IsExported() {
			continue
		}
		sourceField := source.FieldByName(field.Name)
		if !sourceField.IsValid() || !sourceField.Type().AssignableTo(field.Type) {
			return false
		}
		target.Field(i).Set(sourceField)
	}
	return true
}

func (f *fakeCacheStore) Set(_ context.Context, key string, value any, _ time.Duration) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.data[key] = value
	return nil
}

func (f *fakeCacheStore) Delete(_ context.Context, keysToDelete ...string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, key := range keysToDelete {
		delete(f.data, key)
	}
	return nil
}

type allowAllLocker struct{}

func (allowAllLocker) Acquire(context.Context, string, time.Duration) (string, error) {
	return "fake", nil
}

func (allowAllLocker) Release(context.Context, string, string) error { return nil }

func newCachedPosts(repo postsrepo.PostRepository, store *fakeCacheStore) postsrepo.PostRepository {
	return svccache.NewCachedPosts(svccache.CachedPostsDependencies{
		Repo: repo,
		Config: decorator.Config{
			Store:        store,
			Locker:       allowAllLocker{},
			Policy:       lock.NewPolicy(10 * time.Second),
			Flights:      coalescer.NewFlightGroup(),
			QueryTimeout: 3 * time.Second,
			Telemetry:    observability.NullTelemetry{},
			Logger:       zap.NewNop(),
		},
	})
}

func countCall(calls []string, name string) int {
	count := 0
	for _, call := range calls {
		if call == name {
			count++
		}
	}
	return count
}

func TestCachedPostServesRepeatsFromMeta(t *testing.T) {
	stored := storedPost()
	repo := &fakePostRepository{
		post: func(_ context.Context, _ string) (postmodels.Post, error) { return stored, nil },
	}
	cached := newCachedPosts(repo, newFakeCacheStore())

	for i := 0; i < 2; i++ {
		post, err := cached.Post(context.Background(), stored.ID)
		if err != nil {
			t.Fatalf("Post: %v", err)
		}
		if post.Title != stored.Title {
			t.Errorf("post title = %q, want %q", post.Title, stored.Title)
		}
	}
	if count := countCall(repo.calls, "Post"); count != 1 {
		t.Errorf("repository Post calls = %d, want 1 (second read cached)", count)
	}
}

func TestCachedPostBySlugNegativeCachesMisses(t *testing.T) {
	repo := &fakePostRepository{
		postBySlug: func(_ context.Context, _ string) (postmodels.Post, error) {
			return postmodels.Post{}, models.ErrNotFound
		},
	}
	cached := newCachedPosts(repo, newFakeCacheStore())

	for i := 0; i < 2; i++ {
		_, err := cached.PostBySlug(context.Background(), "missing-slug")
		if !errors.Is(err, models.ErrNotFound) {
			t.Fatalf("PostBySlug err = %v, want ErrNotFound", err)
		}
	}
	if count := countCall(repo.calls, "PostBySlug"); count != 1 {
		t.Errorf("repository PostBySlug calls = %d, want 1 (miss negative-cached)", count)
	}
}

func TestCachedPostsFirstPageTrimsAndCaches(t *testing.T) {
	five := make([]postmodels.Post, 5)
	for i := range five {
		five[i] = postmodels.Post{ID: string(rune('a' + i)), Title: "t"}
	}
	repo := &fakePostRepository{
		posts: func(_ context.Context, in postsrepo.ListInput) (postmodels.PostPage, error) {
			return postmodels.PostPage{Posts: five, TotalPosts: 5, TotalPages: 1, Page: in.Page}, nil
		},
	}
	cached := newCachedPosts(repo, newFakeCacheStore())

	for i := 0; i < 2; i++ {
		page, err := cached.Posts(context.Background(), postsrepo.ListInput{Page: 1, Limit: 2})
		if err != nil {
			t.Fatalf("Posts: %v", err)
		}
		if len(page.Posts) != 2 {
			t.Fatalf("page posts = %d, want trimmed to 2", len(page.Posts))
		}
		if page.TotalPosts != 5 || page.TotalPages != 3 || page.Page != 1 {
			t.Errorf("page totals = %+v, want 5 posts over 3 pages at page 1", page)
		}
	}
	if count := countCall(repo.calls, "Posts"); count != 1 {
		t.Errorf("repository Posts calls = %d, want 1 (first page cached)", count)
	}

	if _, err := cached.Posts(context.Background(), postsrepo.ListInput{Page: 2, Limit: 2}); err != nil {
		t.Fatalf("Posts page 2: %v", err)
	}
	if count := countCall(repo.calls, "Posts"); count != 2 {
		t.Errorf("repository Posts calls after page 2 = %d, want 2", count)
	}
}

func TestCachedPostUpdateRefreshesMetaAndLists(t *testing.T) {
	stored := storedPost()
	repo := &fakePostRepository{
		post: func(_ context.Context, _ string) (postmodels.Post, error) { return stored, nil },
		update: func(_ context.Context, _, _ string, in postsrepo.UpdateInput) (postmodels.Post, error) {
			stored.Title = *in.Title
			return stored, nil
		},
		posts: func(_ context.Context, in postsrepo.ListInput) (postmodels.PostPage, error) {
			return postmodels.PostPage{Posts: []postmodels.Post{stored}, TotalPosts: 1, TotalPages: 1, Page: in.Page}, nil
		},
	}
	cached := newCachedPosts(repo, newFakeCacheStore())
	ctx := context.Background()

	if _, err := cached.Post(ctx, stored.ID); err != nil {
		t.Fatalf("seed Post: %v", err)
	}
	if _, err := cached.Posts(ctx, postsrepo.ListInput{Page: 1, Limit: 10}); err != nil {
		t.Fatalf("seed Posts: %v", err)
	}

	if _, err := cached.Update(ctx, stored.AuthorID, stored.ID, postsrepo.UpdateInput{Title: strPtr("Updated Title")}); err != nil {
		t.Fatalf("Update: %v", err)
	}

	post, err := cached.Post(ctx, stored.ID)
	if err != nil {
		t.Fatalf("Post after update: %v", err)
	}
	if post.Title != "Updated Title" {
		t.Errorf("post title = %q, want the updated value served from refreshed meta", post.Title)
	}

	listCalls := countCall(repo.calls, "Posts")
	page, err := cached.Posts(ctx, postsrepo.ListInput{Page: 1, Limit: 10})
	if err != nil {
		t.Fatalf("Posts after update: %v", err)
	}
	if countCall(repo.calls, "Posts") != listCalls+1 {
		t.Errorf("repository Posts calls = %d, want a refetch after invalidation", countCall(repo.calls, "Posts"))
	}
	if len(page.Posts) != 1 || page.Posts[0].Title != "Updated Title" {
		t.Errorf("list after update = %+v, want the updated post", page.Posts)
	}
}

func TestCachedPostSetSummaryInvalidatesOnlyWhenApplied(t *testing.T) {
	stored := storedPost()
	appliedOnce := false
	repo := &fakePostRepository{
		post: func(_ context.Context, _ string) (postmodels.Post, error) { return stored, nil },
		setSummary: func(_ context.Context, _ string, in postsrepo.SetSummaryInput) (bool, error) {
			if appliedOnce {
				return false, nil
			}
			appliedOnce = true
			stored.Summary = in.Summary
			return true, nil
		},
		posts: func(_ context.Context, in postsrepo.ListInput) (postmodels.PostPage, error) {
			return postmodels.PostPage{Posts: []postmodels.Post{stored}, TotalPosts: 1, TotalPages: 1, Page: in.Page}, nil
		},
	}
	cached := newCachedPosts(repo, newFakeCacheStore())
	ctx := context.Background()

	if _, err := cached.Post(ctx, stored.ID); err != nil {
		t.Fatalf("seed Post: %v", err)
	}
	if _, err := cached.Posts(ctx, postsrepo.ListInput{Page: 1, Limit: 10}); err != nil {
		t.Fatalf("seed Posts: %v", err)
	}

	applied, err := cached.SetSummary(ctx, stored.ID, postsrepo.SetSummaryInput{Summary: "Generated summary."})
	if err != nil {
		t.Fatalf("SetSummary: %v", err)
	}
	if !applied {
		t.Fatalf("SetSummary applied = false, want true")
	}

	postCalls := countCall(repo.calls, "Post")
	post, err := cached.Post(ctx, stored.ID)
	if err != nil {
		t.Fatalf("Post after SetSummary: %v", err)
	}
	if post.Summary != "Generated summary." {
		t.Errorf("post summary = %q, want the freshly applied summary (stale meta must be invalidated)", post.Summary)
	}
	if countCall(repo.calls, "Post") != postCalls+1 {
		t.Errorf("repository Post calls = %d, want a refetch after the applied write", countCall(repo.calls, "Post"))
	}

	listCalls := countCall(repo.calls, "Posts")
	if _, err := cached.Posts(ctx, postsrepo.ListInput{Page: 1, Limit: 10}); err != nil {
		t.Fatalf("Posts after SetSummary: %v", err)
	}
	if countCall(repo.calls, "Posts") != listCalls+1 {
		t.Errorf("repository Posts calls = %d, want a refetch after list invalidation", countCall(repo.calls, "Posts"))
	}

	applied, err = cached.SetSummary(ctx, stored.ID, postsrepo.SetSummaryInput{Summary: "Generated summary."})
	if err != nil {
		t.Fatalf("SetSummary(redelivery): %v", err)
	}
	if applied {
		t.Fatalf("SetSummary(redelivery) applied = true, want false")
	}
	postCalls = countCall(repo.calls, "Post")
	if _, err := cached.Post(ctx, stored.ID); err != nil {
		t.Fatalf("Post after redelivery: %v", err)
	}
	if countCall(repo.calls, "Post") != postCalls {
		t.Errorf("repository Post calls = %d, want unchanged %d after a no-op SetSummary", countCall(repo.calls, "Post"), postCalls)
	}
}

func TestCachedPostDeleteMarksMissing(t *testing.T) {
	stored := storedPost()
	repo := &fakePostRepository{
		post: func(_ context.Context, _ string) (postmodels.Post, error) { return stored, nil },
	}
	cached := newCachedPosts(repo, newFakeCacheStore())
	ctx := context.Background()

	if _, err := cached.Post(ctx, stored.ID); err != nil {
		t.Fatalf("seed Post: %v", err)
	}
	if err := cached.Delete(ctx, stored.AuthorID, stored.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	callsAfterDelete := countCall(repo.calls, "Post")

	post, err := cached.Post(ctx, stored.ID)
	if !errors.Is(err, models.ErrNotFound) {
		t.Fatalf("Post after delete err = %v, want ErrNotFound", err)
	}
	if post.ID != "" {
		t.Errorf("post = %+v, want zero value", post)
	}
	if count := countCall(repo.calls, "Post"); count != callsAfterDelete {
		t.Errorf("repository Post calls = %d, want unchanged %d after delete", count, callsAfterDelete)
	}
}

func TestCachedPostWriteErrorsPropagate(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("boom")
	stored := storedPost()

	createRepo := &fakePostRepository{create: func(_ context.Context, _ postmodels.Post) (postmodels.Post, error) {
		return postmodels.Post{}, boom
	}}
	if _, err := newCachedPosts(createRepo, newFakeCacheStore()).Create(ctx, stored); !errors.Is(err, boom) {
		t.Errorf("Create err = %v, want boom", err)
	}

	updateRepo := &fakePostRepository{
		post: func(_ context.Context, _ string) (postmodels.Post, error) { return stored, nil },
		update: func(_ context.Context, _, _ string, _ postsrepo.UpdateInput) (postmodels.Post, error) {
			return postmodels.Post{}, boom
		},
	}
	if _, err := newCachedPosts(updateRepo, newFakeCacheStore()).Update(ctx, stored.AuthorID, stored.ID, postsrepo.UpdateInput{}); !errors.Is(err, boom) {
		t.Errorf("Update err = %v, want boom", err)
	}

	summaryRepo := &fakePostRepository{
		post:       func(_ context.Context, _ string) (postmodels.Post, error) { return stored, nil },
		setSummary: func(_ context.Context, _ string, _ postsrepo.SetSummaryInput) (bool, error) { return false, boom },
	}
	if _, err := newCachedPosts(summaryRepo, newFakeCacheStore()).SetSummary(ctx, stored.ID, postsrepo.SetSummaryInput{Summary: "s"}); !errors.Is(err, boom) {
		t.Errorf("SetSummary err = %v, want boom", err)
	}

	markFailedRepo := &fakePostRepository{
		post: func(_ context.Context, _ string) (postmodels.Post, error) { return stored, nil },
		markFailed: func(_ context.Context, _ string, _ postsrepo.MarkSummaryFailedInput) (bool, error) {
			return false, boom
		},
	}
	if _, err := newCachedPosts(markFailedRepo, newFakeCacheStore()).MarkSummaryFailed(ctx, stored.ID, postsrepo.MarkSummaryFailedInput{}); !errors.Is(err, boom) {
		t.Errorf("MarkSummaryFailed err = %v, want boom", err)
	}

	deleteRepo := &fakePostRepository{
		post:   func(_ context.Context, _ string) (postmodels.Post, error) { return stored, nil },
		delete: func(_ context.Context, _, _ string) error { return boom },
	}
	if err := newCachedPosts(deleteRepo, newFakeCacheStore()).Delete(ctx, stored.AuthorID, stored.ID); !errors.Is(err, boom) {
		t.Errorf("Delete err = %v, want boom", err)
	}
}

func TestCachedMarkSummaryFailedInvalidatesAppliedPost(t *testing.T) {
	ctx := context.Background()
	stored := storedPost()
	stored.SummaryStatus = postmodels.SummaryStatusPending
	repo := &fakePostRepository{
		post: func(_ context.Context, _ string) (postmodels.Post, error) { return stored, nil },
		markFailed: func(_ context.Context, _ string, _ postsrepo.MarkSummaryFailedInput) (bool, error) {
			stored.SummaryStatus = postmodels.SummaryStatusFailed
			return true, nil
		},
	}
	cached := newCachedPosts(repo, newFakeCacheStore())

	if _, err := cached.Post(ctx, stored.ID); err != nil {
		t.Fatalf("prime cache: %v", err)
	}
	applied, err := cached.MarkSummaryFailed(ctx, stored.ID, postsrepo.MarkSummaryFailedInput{BaseUpdatedAt: stored.UpdatedAt})
	if err != nil || !applied {
		t.Fatalf("MarkSummaryFailed = (%v, %v), want (true, nil)", applied, err)
	}
	got, err := cached.Post(ctx, stored.ID)
	if err != nil {
		t.Fatalf("Post after mark: %v", err)
	}
	if got.SummaryStatus != postmodels.SummaryStatusFailed {
		t.Errorf("status after mark = %q, want FAILED (stale cache entry must be invalidated)", got.SummaryStatus)
	}
}

func TestCachedPostListingsPropagateErrorsAndPassPagesThrough(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("boom")
	stored := storedPost()

	postsBoom := &fakePostRepository{posts: func(_ context.Context, _ postsrepo.ListInput) (postmodels.PostPage, error) {
		return postmodels.PostPage{}, boom
	}}
	if _, err := newCachedPosts(postsBoom, newFakeCacheStore()).Posts(ctx, postsrepo.ListInput{Page: 1, Limit: 10}); !errors.Is(err, boom) {
		t.Errorf("Posts err = %v, want boom", err)
	}

	authorBoom := &fakePostRepository{postsByAuthor: func(_ context.Context, _ postsrepo.AuthorInput) (postmodels.PostPage, error) {
		return postmodels.PostPage{}, boom
	}}
	cachedAuthor := newCachedPosts(authorBoom, newFakeCacheStore())
	if _, err := cachedAuthor.PostsByAuthor(ctx, postsrepo.AuthorInput{AuthorID: "author-1", Page: 1, Limit: 10}); !errors.Is(err, boom) {
		t.Errorf("PostsByAuthor err = %v, want boom", err)
	}
	authorBoom.postsByAuthor = func(_ context.Context, in postsrepo.AuthorInput) (postmodels.PostPage, error) {
		return postmodels.PostPage{Posts: []postmodels.Post{stored}, Page: in.Page}, nil
	}
	page, err := cachedAuthor.PostsByAuthor(ctx, postsrepo.AuthorInput{AuthorID: "author-1", Page: 2, Limit: 10})
	if err != nil || page.Page != 2 || len(page.Posts) != 1 {
		t.Errorf("PostsByAuthor page 2 = (%+v, %v), want the repository page passed through", page, err)
	}

	tagBoom := &fakePostRepository{postsByTag: func(_ context.Context, _ postsrepo.TagInput) (postmodels.PostPage, error) {
		return postmodels.PostPage{}, boom
	}}
	cachedTag := newCachedPosts(tagBoom, newFakeCacheStore())
	if _, err := cachedTag.PostsByTag(ctx, postsrepo.TagInput{Tag: "golang", Page: 1, Limit: 10}); !errors.Is(err, boom) {
		t.Errorf("PostsByTag err = %v, want boom", err)
	}
	tagBoom.postsByTag = func(_ context.Context, in postsrepo.TagInput) (postmodels.PostPage, error) {
		return postmodels.PostPage{Posts: []postmodels.Post{stored}, Page: in.Page}, nil
	}
	page, err = cachedTag.PostsByTag(ctx, postsrepo.TagInput{Tag: "golang", Page: 2, Limit: 10})
	if err != nil || page.Page != 2 || len(page.Posts) != 1 {
		t.Errorf("PostsByTag page 2 = (%+v, %v), want the repository page passed through", page, err)
	}
}

func TestCachedPostsByIDsDelegates(t *testing.T) {
	stored := storedPost()
	repo := &fakePostRepository{postsByIDs: func(_ context.Context, ids []string) ([]postmodels.Post, error) {
		if len(ids) != 1 || ids[0] != stored.ID {
			return nil, errors.New("unexpected ids")
		}
		return []postmodels.Post{stored}, nil
	}}
	posts, err := newCachedPosts(repo, newFakeCacheStore()).PostsByIDs(context.Background(), []string{stored.ID})
	if err != nil || len(posts) != 1 || posts[0].ID != stored.ID {
		t.Errorf("PostsByIDs = (%+v, %v), want the stored post", posts, err)
	}
	if count := countCall(repo.calls, "PostsByIDs"); count != 1 {
		t.Errorf("repository PostsByIDs calls = %d, want 1", count)
	}
}

func TestCachedPostNormalizesNilTagsAndEmptyPage(t *testing.T) {
	ctx := context.Background()
	stored := storedPost()
	stored.Tags = nil
	repo := &fakePostRepository{
		post: func(_ context.Context, _ string) (postmodels.Post, error) { return stored, nil },
		posts: func(_ context.Context, in postsrepo.ListInput) (postmodels.PostPage, error) {
			return postmodels.PostPage{Page: in.Page}, nil
		},
	}
	cached := newCachedPosts(repo, newFakeCacheStore())

	if _, err := cached.Post(ctx, stored.ID); err != nil {
		t.Fatalf("seed Post: %v", err)
	}
	post, err := cached.Post(ctx, stored.ID)
	if err != nil {
		t.Fatalf("Post from cache: %v", err)
	}
	if post.Tags == nil {
		t.Error("cached post Tags = nil, want an empty slice")
	}

	if _, err := cached.Posts(ctx, postsrepo.ListInput{Page: 1, Limit: 10}); err != nil {
		t.Fatalf("seed Posts: %v", err)
	}
	page, err := cached.Posts(ctx, postsrepo.ListInput{Page: 1, Limit: 10})
	if err != nil {
		t.Fatalf("Posts from cache: %v", err)
	}
	if page.Posts == nil {
		t.Error("cached page Posts = nil, want an empty slice")
	}
}
