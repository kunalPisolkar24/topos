package services_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	eventmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/events"
	postmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/posts"
	tagmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/tags"
	eventsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/events"
	postsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/posts"
	tagsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/tags"
	postservice "github.com/kunalPisolkar24/topos/services/content/internal/services/posts"
)

type fakePostRepository struct {
	create        func(ctx context.Context, post postmodels.Post) (postmodels.Post, error)
	post          func(ctx context.Context, id string) (postmodels.Post, error)
	postBySlug    func(ctx context.Context, slug string) (postmodels.Post, error)
	update        func(ctx context.Context, authorID, id string, in postsrepo.UpdateInput) (postmodels.Post, error)
	delete        func(ctx context.Context, authorID, id string) error
	setSummary    func(ctx context.Context, id string, in postsrepo.SetSummaryInput) (bool, error)
	markFailed    func(ctx context.Context, id string, in postsrepo.MarkSummaryFailedInput) (bool, error)
	posts         func(ctx context.Context, in postsrepo.ListInput) (postmodels.PostPage, error)
	postsByAuthor func(ctx context.Context, in postsrepo.AuthorInput) (postmodels.PostPage, error)
	postsByTag    func(ctx context.Context, in postsrepo.TagInput) (postmodels.PostPage, error)
	postsByIDs    func(ctx context.Context, ids []string) ([]postmodels.Post, error)

	calls []string
}

func stampPost(post postmodels.Post) postmodels.Post {
	stamp := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	if post.CreatedAt.IsZero() {
		post.CreatedAt = stamp
	}
	if post.UpdatedAt.IsZero() {
		post.UpdatedAt = stamp
	}
	return post
}

func (f *fakePostRepository) Create(ctx context.Context, post postmodels.Post) (postmodels.Post, error) {
	f.calls = append(f.calls, "Create")
	if f.create == nil {
		if post.ID == "" {
			post.ID = "post-1"
		}
		return stampPost(post), nil
	}
	stored, err := f.create(ctx, post)
	if err != nil {
		return stored, err
	}
	if stored.ID == "" {
		stored.ID = "post-1"
	}
	return stampPost(stored), nil
}

func (f *fakePostRepository) Post(ctx context.Context, id string) (postmodels.Post, error) {
	f.calls = append(f.calls, "Post")
	if f.post == nil {
		return postmodels.Post{}, models.ErrNotFound
	}
	stored, err := f.post(ctx, id)
	if err != nil {
		return stored, err
	}
	return stampPost(stored), nil
}

func (f *fakePostRepository) PostBySlug(ctx context.Context, slug string) (postmodels.Post, error) {
	f.calls = append(f.calls, "PostBySlug")
	if f.postBySlug == nil {
		return postmodels.Post{}, models.ErrNotFound
	}
	stored, err := f.postBySlug(ctx, slug)
	if err != nil {
		return stored, err
	}
	return stampPost(stored), nil
}

func (f *fakePostRepository) Update(ctx context.Context, authorID, id string, in postsrepo.UpdateInput) (postmodels.Post, error) {
	f.calls = append(f.calls, "Update")
	if f.update == nil {
		return postmodels.Post{}, nil
	}
	stored, err := f.update(ctx, authorID, id, in)
	if err != nil {
		return stored, err
	}
	return stampPost(stored), nil
}

func (f *fakePostRepository) Delete(ctx context.Context, authorID, id string) error {
	f.calls = append(f.calls, "Delete")
	if f.delete == nil {
		return nil
	}
	return f.delete(ctx, authorID, id)
}

func (f *fakePostRepository) SetSummary(ctx context.Context, id string, in postsrepo.SetSummaryInput) (bool, error) {
	f.calls = append(f.calls, "SetSummary")
	if f.setSummary == nil {
		return false, nil
	}
	return f.setSummary(ctx, id, in)
}

func (f *fakePostRepository) MarkSummaryFailed(ctx context.Context, id string, in postsrepo.MarkSummaryFailedInput) (bool, error) {
	f.calls = append(f.calls, "MarkSummaryFailed")
	if f.markFailed == nil {
		return false, nil
	}
	return f.markFailed(ctx, id, in)
}

func (f *fakePostRepository) Posts(ctx context.Context, in postsrepo.ListInput) (postmodels.PostPage, error) {
	f.calls = append(f.calls, "Posts")
	if f.posts == nil {
		return postmodels.PostPage{}, nil
	}
	return f.posts(ctx, in)
}

func (f *fakePostRepository) PostsByAuthor(ctx context.Context, in postsrepo.AuthorInput) (postmodels.PostPage, error) {
	f.calls = append(f.calls, "PostsByAuthor")
	if f.postsByAuthor == nil {
		return postmodels.PostPage{}, nil
	}
	return f.postsByAuthor(ctx, in)
}

func (f *fakePostRepository) PostsByTag(ctx context.Context, in postsrepo.TagInput) (postmodels.PostPage, error) {
	f.calls = append(f.calls, "PostsByTag")
	if f.postsByTag == nil {
		return postmodels.PostPage{}, nil
	}
	return f.postsByTag(ctx, in)
}

func (f *fakePostRepository) PostsByIDs(ctx context.Context, ids []string) ([]postmodels.Post, error) {
	f.calls = append(f.calls, "PostsByIDs")
	if f.postsByIDs == nil {
		return nil, nil
	}
	return f.postsByIDs(ctx, ids)
}

type fakeTagRepository struct {
	createOrFind func(ctx context.Context, name string) (tagmodels.Tag, error)
	tags         func(ctx context.Context, in tagsrepo.SearchInput) (tagmodels.TagPage, error)

	ensured []string
}

func (f *fakeTagRepository) CreateOrFind(ctx context.Context, name string) (tagmodels.Tag, error) {
	f.ensured = append(f.ensured, name)
	if f.createOrFind == nil {
		return tagmodels.Tag{ID: "tag-" + name, Name: name}, nil
	}
	return f.createOrFind(ctx, name)
}

func (f *fakeTagRepository) Tags(ctx context.Context, in tagsrepo.SearchInput) (tagmodels.TagPage, error) {
	if f.tags == nil {
		return tagmodels.TagPage{}, nil
	}
	return f.tags(ctx, in)
}

func tickClock() func() time.Time {
	next := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	return func() time.Time {
		now := next
		next = next.Add(time.Second)
		return now
	}
}

type fakeEventRepository struct {
	appendFn    func(ctx context.Context, event eventmodels.OutboxEvent) (eventmodels.OutboxEvent, error)
	appended    []eventmodels.OutboxEvent
	seqs        map[string]int64
	seqErr      error
	seqOverride *int64
}

func (f *fakeEventRepository) Append(ctx context.Context, event eventmodels.OutboxEvent) (eventmodels.OutboxEvent, error) {
	if f.appendFn != nil {
		return f.appendFn(ctx, event)
	}
	f.appended = append(f.appended, event)
	return event, nil
}

func (f *fakeEventRepository) NextSeq(_ context.Context, aggregateID string) (int64, error) {
	if f.seqErr != nil {
		return 0, f.seqErr
	}
	if f.seqOverride != nil {
		return *f.seqOverride, nil
	}
	if f.seqs == nil {
		f.seqs = map[string]int64{}
	}
	f.seqs[aggregateID]++
	return f.seqs[aggregateID], nil
}

func (f *fakeEventRepository) Event(context.Context, string) (eventmodels.OutboxEvent, error) {
	return eventmodels.OutboxEvent{}, models.ErrNotFound
}

func (f *fakeEventRepository) Claim(context.Context, eventsrepo.ClaimInput) ([]eventmodels.OutboxEvent, error) {
	return nil, nil
}

func (f *fakeEventRepository) MarkPublished(context.Context, string, string) error { return nil }
func (f *fakeEventRepository) MarkFailed(context.Context, string, string, error) error {
	return nil
}
func (f *fakeEventRepository) ResetForReplay(context.Context, string) error { return nil }
func (f *fakeEventRepository) ListDead(context.Context, eventsrepo.DeadInput) (eventsrepo.DeadPage, error) {
	return eventsrepo.DeadPage{}, nil
}

type fakeTransactor struct{}

func (fakeTransactor) WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

func newPostService(posts *fakePostRepository, tags *fakeTagRepository) postservice.PostService {
	return newPostServiceWithEvents(posts, tags, &fakeEventRepository{})
}

func newPostServiceWithEvents(posts *fakePostRepository, tags *fakeTagRepository, events *fakeEventRepository) postservice.PostService {
	return postservice.NewPostService(postservice.PostDependencies{Posts: posts, Tags: tags, Events: events, Tx: fakeTransactor{}, Clock: tickClock()})
}

func strPtr(value string) *string { return &value }

func storedPost() postmodels.Post {
	return postmodels.Post{
		ID:            "post-1",
		Title:         "Original Title",
		Body:          "original body",
		Slug:          "original-title-20261224100000.000000000",
		AuthorID:      "author-1",
		Tags:          []string{"golang"},
		Summary:       "a summary",
		SummaryStatus: postmodels.SummaryStatusCompleted,
	}
}

func TestCreatePostNormalizesAndStamps(t *testing.T) {
	var saved postmodels.Post
	posts := &fakePostRepository{
		create: func(_ context.Context, post postmodels.Post) (postmodels.Post, error) {
			saved = post
			post.ID = "post-1"
			return post, nil
		},
	}
	tags := &fakeTagRepository{}
	service := newPostService(posts, tags)

	summary := "  a summary  "
	created, err := service.CreatePost(context.Background(), "author-1", postservice.CreatePostInput{
		Title: "  Hello World  ", Body: "  body  ", Summary: &summary,
		Tags: []string{" golang ", "golang", "mongo"},
	})
	if err != nil {
		t.Fatalf("CreatePost: %v", err)
	}
	if created.ID != "post-1" {
		t.Errorf("created id = %q, want post-1", created.ID)
	}
	if saved.Title != "Hello World" || saved.Body != "body" {
		t.Errorf("saved title/body = %q/%q, want trimmed values", saved.Title, saved.Body)
	}
	if !strings.HasPrefix(saved.Slug, "hello-world-") {
		t.Errorf("slug = %q, want the hello-world prefix", saved.Slug)
	}
	if len(saved.Tags) != 2 || saved.Tags[0] != "golang" || saved.Tags[1] != "mongo" {
		t.Errorf("saved tags = %v, want deduped [golang mongo]", saved.Tags)
	}
	if saved.Summary != "a summary" || saved.SummaryStatus != postmodels.SummaryStatusCompleted {
		t.Errorf("summary = %q/%q, want trimmed completed summary", saved.Summary, saved.SummaryStatus)
	}
	if len(tags.ensured) != 2 || tags.ensured[0] != "golang" || tags.ensured[1] != "mongo" {
		t.Errorf("ensured tags = %v, want both post tags registered", tags.ensured)
	}
}

func TestCreatePostWithoutSummaryIsPending(t *testing.T) {
	posts := &fakePostRepository{}
	service := newPostService(posts, &fakeTagRepository{})

	created, err := service.CreatePost(context.Background(), "author-1", postservice.CreatePostInput{Title: "T", Body: "B"})
	if err != nil {
		t.Fatalf("CreatePost: %v", err)
	}
	if created.SummaryStatus != postmodels.SummaryStatusPending {
		t.Errorf("status = %q, want PENDING", created.SummaryStatus)
	}
}

func TestCreatePostRetriesSlugCollisions(t *testing.T) {
	attempts := 0
	slugs := []string{}
	posts := &fakePostRepository{
		create: func(_ context.Context, post postmodels.Post) (postmodels.Post, error) {
			attempts++
			slugs = append(slugs, post.Slug)
			if attempts < 3 {
				return postmodels.Post{}, models.ErrConflict
			}
			post.ID = "post-1"
			return post, nil
		},
	}
	service := newPostService(posts, &fakeTagRepository{})

	if _, err := service.CreatePost(context.Background(), "author-1", postservice.CreatePostInput{Title: "T", Body: "B"}); err != nil {
		t.Fatalf("CreatePost: %v", err)
	}
	if attempts != 3 {
		t.Fatalf("attempts = %d, want 3", attempts)
	}
	if slugs[0] == slugs[1] || slugs[1] == slugs[2] {
		t.Errorf("slugs = %v, want a fresh slug per attempt", slugs)
	}
}

func TestCreatePostGivesUpAfterSlugAttempts(t *testing.T) {
	attempts := 0
	posts := &fakePostRepository{
		create: func(_ context.Context, _ postmodels.Post) (postmodels.Post, error) {
			attempts++
			return postmodels.Post{}, models.ErrConflict
		},
	}
	service := newPostService(posts, &fakeTagRepository{})

	_, err := service.CreatePost(context.Background(), "author-1", postservice.CreatePostInput{Title: "T", Body: "B"})
	if !errors.Is(err, models.ErrConflict) {
		t.Fatalf("err = %v, want a wrapped ErrConflict", err)
	}
	if attempts != 5 {
		t.Errorf("attempts = %d, want 5", attempts)
	}
}

func TestCreatePostSurfacesNonConflictErrorsImmediately(t *testing.T) {
	attempts := 0
	posts := &fakePostRepository{
		create: func(_ context.Context, _ postmodels.Post) (postmodels.Post, error) {
			attempts++
			return postmodels.Post{}, models.ErrUnavailable
		},
	}
	service := newPostService(posts, &fakeTagRepository{})

	_, err := service.CreatePost(context.Background(), "author-1", postservice.CreatePostInput{Title: "T", Body: "B"})
	if !errors.Is(err, models.ErrUnavailable) {
		t.Fatalf("err = %v, want ErrUnavailable", err)
	}
	if attempts != 1 {
		t.Errorf("attempts = %d, want exactly 1", attempts)
	}
}

func TestCreatePostValidationAndEnsureTagsFailure(t *testing.T) {
	posts := &fakePostRepository{}
	service := newPostService(posts, &fakeTagRepository{})

	for name, in := range map[string]postservice.CreatePostInput{
		"empty title":  {Title: " ", Body: "B"},
		"empty body":   {Title: "T", Body: ""},
		"overlong tag": {Title: "T", Body: "B", Tags: []string{strings.Repeat("a", 65)}},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := service.CreatePost(context.Background(), "author-1", in); err == nil {
				t.Fatalf("CreatePost(%+v) = nil error, want a validation failure", in)
			}
		})
	}
	if len(posts.calls) != 0 {
		t.Errorf("repository calls = %v, want none on validation failure", posts.calls)
	}

	failingTags := &fakeTagRepository{
		createOrFind: func(_ context.Context, _ string) (tagmodels.Tag, error) {
			return tagmodels.Tag{}, errors.New("tag store down")
		},
	}
	service = newPostService(&fakePostRepository{}, failingTags)
	if _, err := service.CreatePost(context.Background(), "author-1", postservice.CreatePostInput{
		Title: "T", Body: "B", Tags: []string{"golang"},
	}); err != nil {
		t.Fatalf("CreatePost with failing ensureTags = %v, want success", err)
	}
}

func TestGetPostValidation(t *testing.T) {
	service := newPostService(&fakePostRepository{}, &fakeTagRepository{})

	if _, err := service.GetPost(context.Background(), "  "); err == nil {
		t.Error("GetPost with blank id = nil error, want a validation failure")
	}
	if _, err := service.GetPostBySlug(context.Background(), ""); err == nil {
		t.Error("GetPostBySlug with blank slug = nil error, want a validation failure")
	}
	if _, err := service.GetPost(context.Background(), "missing"); !errors.Is(err, models.ErrNotFound) {
		t.Errorf("GetPost missing err = %v, want ErrNotFound", err)
	}
}

func TestListValidation(t *testing.T) {
	service := newPostService(&fakePostRepository{}, &fakeTagRepository{})

	if _, err := service.ListPostsByAuthor(context.Background(), "  ", postservice.ListPostsInput{}); err == nil {
		t.Error("ListPostsByAuthor with blank author = nil error, want a validation failure")
	}
	if _, err := service.ListPostsByTag(context.Background(), "", postservice.ListPostsInput{}); err == nil {
		t.Error("ListPostsByTag with blank tag = nil error, want a validation failure")
	}
}

func TestGetPostsByIDs(t *testing.T) {
	var captured []string
	posts := &fakePostRepository{
		postsByIDs: func(_ context.Context, ids []string) ([]postmodels.Post, error) {
			captured = ids
			return []postmodels.Post{{ID: "post-1"}, {ID: "post-2"}}, nil
		},
	}
	service := newPostService(posts, &fakeTagRepository{})

	got, err := service.GetPostsByIDs(context.Background(), []string{"post-1", "", "post-2", "post-1", "  "})
	if err != nil {
		t.Fatalf("GetPostsByIDs: %v", err)
	}
	if !slices.Equal(captured, []string{"post-1", "post-2"}) {
		t.Errorf("repository ids = %v, want deduped [post-1 post-2]", captured)
	}
	if len(got) != 2 {
		t.Errorf("GetPostsByIDs = %v, want the 2 found posts", got)
	}

	posts.calls = nil
	got, err = service.GetPostsByIDs(context.Background(), []string{"", "  "})
	if err != nil {
		t.Fatalf("GetPostsByIDs blank: %v", err)
	}
	if len(got) != 0 || len(posts.calls) != 0 {
		t.Errorf("GetPostsByIDs blank = %v calls %v, want empty and no repository call", got, posts.calls)
	}

	failing := newPostService(&fakePostRepository{
		postsByIDs: func(_ context.Context, _ []string) ([]postmodels.Post, error) {
			return nil, errors.New("mongo down")
		},
	}, &fakeTagRepository{})
	if _, err := failing.GetPostsByIDs(context.Background(), []string{"post-1"}); err == nil {
		t.Error("GetPostsByIDs with failing repository = nil error, want the failure")
	}
}

func TestUpdatePostTitleChangeRegeneratesSlugAndStalesSummary(t *testing.T) {
	existing := storedPost()
	var captured postsrepo.UpdateInput
	posts := &fakePostRepository{
		post: func(_ context.Context, _ string) (postmodels.Post, error) { return existing, nil },
		update: func(_ context.Context, _, _ string, in postsrepo.UpdateInput) (postmodels.Post, error) {
			captured = in
			existing.Title = *in.Title
			existing.Slug = *in.Slug
			return existing, nil
		},
	}
	service := newPostService(posts, &fakeTagRepository{})

	if _, err := service.UpdatePost(context.Background(), "author-1", "post-1", postservice.UpdatePostInput{
		Title: strPtr("  A New Title  "),
	}); err != nil {
		t.Fatalf("UpdatePost: %v", err)
	}
	if captured.Title == nil || *captured.Title != "A New Title" {
		t.Errorf("title update = %v, want the trimmed title", captured.Title)
	}
	if captured.Slug == nil || !strings.HasPrefix(*captured.Slug, "a-new-title-") {
		t.Errorf("slug update = %v, want a regenerated slug", captured.Slug)
	}
	if captured.Summary == nil || *captured.Summary != "" {
		t.Errorf("summary update = %v, want cleared", captured.Summary)
	}
	if captured.SummaryStatus == nil || *captured.SummaryStatus != postmodels.SummaryStatusPending {
		t.Errorf("summary status update = %v, want PENDING", captured.SummaryStatus)
	}
	if captured.Body != nil || captured.Tags != nil {
		t.Errorf("untouched fields = body %v tags %v, want nil", captured.Body, captured.Tags)
	}
}

func TestUpdatePostBodyChangeStalesSummaryWithoutSlug(t *testing.T) {
	existing := storedPost()
	var captured postsrepo.UpdateInput
	posts := &fakePostRepository{
		post: func(_ context.Context, _ string) (postmodels.Post, error) { return existing, nil },
		update: func(_ context.Context, _, _ string, in postsrepo.UpdateInput) (postmodels.Post, error) {
			captured = in
			return existing, nil
		},
	}
	service := newPostService(posts, &fakeTagRepository{})

	if _, err := service.UpdatePost(context.Background(), "author-1", "post-1", postservice.UpdatePostInput{
		Title: strPtr("Original Title"),
		Body:  strPtr("rewritten body"),
	}); err != nil {
		t.Fatalf("UpdatePost: %v", err)
	}
	if captured.Title != nil || captured.Slug != nil {
		t.Errorf("title/slug updates = %v/%v, want nil for an unchanged title", captured.Title, captured.Slug)
	}
	if captured.SummaryStatus == nil || *captured.SummaryStatus != postmodels.SummaryStatusPending {
		t.Errorf("summary status update = %v, want PENDING after a body change", captured.SummaryStatus)
	}
}

func TestUpdatePostImageOnlyKeepsSummary(t *testing.T) {
	existing := storedPost()
	var captured postsrepo.UpdateInput
	posts := &fakePostRepository{
		post: func(_ context.Context, _ string) (postmodels.Post, error) { return existing, nil },
		update: func(_ context.Context, _, _ string, in postsrepo.UpdateInput) (postmodels.Post, error) {
			captured = in
			return existing, nil
		},
	}
	service := newPostService(posts, &fakeTagRepository{})

	if _, err := service.UpdatePost(context.Background(), "author-1", "post-1", postservice.UpdatePostInput{
		ImageURL: strPtr("https://cdn.example.com/cover.png"),
	}); err != nil {
		t.Fatalf("UpdatePost: %v", err)
	}
	if captured.Summary != nil || captured.SummaryStatus != nil || captured.Slug != nil {
		t.Errorf("summary/slug updates = %v/%v/%v, want all nil", captured.Summary, captured.SummaryStatus, captured.Slug)
	}
	if captured.ImageURL == nil || *captured.ImageURL != "https://cdn.example.com/cover.png" {
		t.Errorf("image update = %v, want the new cover", captured.ImageURL)
	}
}

func TestUpdatePostTagsNormalizeAndEnsure(t *testing.T) {
	existing := storedPost()
	var captured postsrepo.UpdateInput
	posts := &fakePostRepository{
		post: func(_ context.Context, _ string) (postmodels.Post, error) { return existing, nil },
		update: func(_ context.Context, _, _ string, in postsrepo.UpdateInput) (postmodels.Post, error) {
			captured = in
			existing.Tags = in.Tags
			return existing, nil
		},
	}
	tags := &fakeTagRepository{}
	service := newPostService(posts, tags)

	if _, err := service.UpdatePost(context.Background(), "author-1", "post-1", postservice.UpdatePostInput{
		Tags: []string{" mongo ", "mongo", "redis"},
	}); err != nil {
		t.Fatalf("UpdatePost: %v", err)
	}
	if len(captured.Tags) != 2 || captured.Tags[0] != "mongo" {
		t.Errorf("tags update = %v, want normalized [mongo redis]", captured.Tags)
	}
	if len(tags.ensured) != 2 {
		t.Errorf("ensured = %v, want the new tags registered", tags.ensured)
	}
}

func TestUpdateAndDeleteRejectNonAuthorAndMissing(t *testing.T) {
	posts := &fakePostRepository{
		post: func(_ context.Context, id string) (postmodels.Post, error) {
			if id == "post-1" {
				return storedPost(), nil
			}
			return postmodels.Post{}, models.ErrNotFound
		},
	}
	service := newPostService(posts, &fakeTagRepository{})

	_, err := service.UpdatePost(context.Background(), "author-2", "post-1", postservice.UpdatePostInput{Title: strPtr("Hijack")})
	if !errors.Is(err, models.ErrForbidden) {
		t.Errorf("UpdatePost by another author err = %v, want ErrForbidden", err)
	}
	if err := service.DeletePost(context.Background(), "author-2", "post-1"); !errors.Is(err, models.ErrForbidden) {
		t.Errorf("DeletePost by another author err = %v, want ErrForbidden", err)
	}
	_, err = service.UpdatePost(context.Background(), "author-1", "missing", postservice.UpdatePostInput{Title: strPtr("X")})
	if !errors.Is(err, models.ErrNotFound) {
		t.Errorf("UpdatePost missing err = %v, want ErrNotFound", err)
	}
	if err := service.DeletePost(context.Background(), "author-1", "post-1"); err != nil {
		t.Errorf("DeletePost by author = %v, want nil", err)
	}
	for _, call := range posts.calls {
		if call == "Update" {
			t.Errorf("repository calls = %v, want no Update after a refusal", posts.calls)
		}
	}
}

func TestCreatePostAppendsCreatedEvent(t *testing.T) {
	events := &fakeEventRepository{}
	posts := &fakePostRepository{
		create: func(_ context.Context, post postmodels.Post) (postmodels.Post, error) {
			post.ID = "post-1"
			return post, nil
		},
	}
	service := newPostServiceWithEvents(posts, &fakeTagRepository{}, events)

	created, err := service.CreatePost(context.Background(), "author-1", postservice.CreatePostInput{Title: "T", Body: "B"})
	if err != nil {
		t.Fatalf("CreatePost: %v", err)
	}
	if len(events.appended) != 1 {
		t.Fatalf("appended events = %d, want 1", len(events.appended))
	}
	event := events.appended[0]
	if event.Type != eventmodels.EventTypePostCreated || event.Topic != eventmodels.TopicPosts ||
		event.Key != created.ID || event.AggregateID != created.ID || event.Seq != 1 ||
		event.Status != eventmodels.OutboxStatusPending {
		t.Errorf("event = %+v, want pending post.created seq 1 for %s", event, created.ID)
	}
	if event.PayloadJSON != "" {
		t.Errorf("event payload = %q, want empty", event.PayloadJSON)
	}
}

func TestCreatePostAppendFailureSkipsEnsureTags(t *testing.T) {
	boom := errors.New("outbox down")
	events := &fakeEventRepository{
		appendFn: func(context.Context, eventmodels.OutboxEvent) (eventmodels.OutboxEvent, error) {
			return eventmodels.OutboxEvent{}, boom
		},
	}
	tags := &fakeTagRepository{}
	service := newPostServiceWithEvents(&fakePostRepository{}, tags, events)

	_, err := service.CreatePost(context.Background(), "author-1", postservice.CreatePostInput{Title: "T", Body: "B", Tags: []string{"golang"}})
	if !errors.Is(err, boom) {
		t.Fatalf("CreatePost err = %v, want the append failure", err)
	}
	if len(tags.ensured) != 0 {
		t.Errorf("ensured tags = %v, want none after a failed append", tags.ensured)
	}
}

func TestUpdateAndDeleteAppendEvents(t *testing.T) {
	events := &fakeEventRepository{}
	existing := storedPost()
	posts := &fakePostRepository{
		post: func(_ context.Context, _ string) (postmodels.Post, error) { return existing, nil },
		update: func(_ context.Context, _, _ string, in postsrepo.UpdateInput) (postmodels.Post, error) {
			existing.Title = *in.Title
			return existing, nil
		},
	}
	service := newPostServiceWithEvents(posts, &fakeTagRepository{}, events)
	ctx := context.Background()

	if _, err := service.UpdatePost(ctx, "author-1", "post-1", postservice.UpdatePostInput{Title: strPtr("A New Title")}); err != nil {
		t.Fatalf("UpdatePost: %v", err)
	}
	if err := service.DeletePost(ctx, "author-1", "post-1"); err != nil {
		t.Fatalf("DeletePost: %v", err)
	}
	if len(events.appended) != 2 {
		t.Fatalf("appended events = %+v, want update + tombstone", events.appended)
	}
	updated := events.appended[0]
	if updated.Type != eventmodels.EventTypePostUpdated || updated.Seq != 1 || updated.PayloadJSON != "" {
		t.Errorf("update event = %+v, want empty-payload post.updated seq 1", updated)
	}
	tombstone := events.appended[1]
	if tombstone.Type != eventmodels.EventTypePostDeleted || tombstone.Seq != 2 || tombstone.PayloadJSON != "" {
		t.Errorf("delete event = %+v, want empty post.deleted tombstone seq 2", tombstone)
	}
}

func TestSetSummaryAppendsOnlyWhenApplied(t *testing.T) {
	ctx := context.Background()

	events := &fakeEventRepository{}
	appliedPosts := &fakePostRepository{
		post:       func(_ context.Context, _ string) (postmodels.Post, error) { return storedPost(), nil },
		setSummary: func(_ context.Context, _ string, _ postsrepo.SetSummaryInput) (bool, error) { return true, nil },
	}
	service := newPostServiceWithEvents(appliedPosts, &fakeTagRepository{}, events)
	applied, err := service.SetSummary(ctx, "post-1", postservice.SetSummaryInput{Summary: "  Generated summary. ", BaseUpdatedAt: time.Now()})
	if err != nil || !applied {
		t.Fatalf("SetSummary = (%v, %v), want (true, nil)", applied, err)
	}
	if len(events.appended) != 1 {
		t.Fatalf("appended events = %d, want 1", len(events.appended))
	}
	event := events.appended[0]
	if event.Type != eventmodels.EventTypePostUpdated || event.PayloadJSON != "" {
		t.Errorf("event = %+v, want empty-payload post.updated", event)
	}

	noopEvents := &fakeEventRepository{}
	noopPosts := &fakePostRepository{
		post:       func(_ context.Context, _ string) (postmodels.Post, error) { return storedPost(), nil },
		setSummary: func(_ context.Context, _ string, _ postsrepo.SetSummaryInput) (bool, error) { return false, nil },
	}
	noopService := newPostServiceWithEvents(noopPosts, &fakeTagRepository{}, noopEvents)
	applied, err = noopService.SetSummary(ctx, "post-1", postservice.SetSummaryInput{Summary: "Generated summary.", BaseUpdatedAt: time.Now()})
	if err != nil || applied {
		t.Fatalf("SetSummary redelivery = (%v, %v), want (false, nil)", applied, err)
	}
	if len(noopEvents.appended) != 0 {
		t.Errorf("appended events = %+v, want none on a no-op redelivery", noopEvents.appended)
	}
}

func TestMarkSummaryFailedNeverAppendsEvent(t *testing.T) {
	ctx := context.Background()
	base := time.Now()

	events := &fakeEventRepository{}
	appliedPosts := &fakePostRepository{
		post: func(_ context.Context, _ string) (postmodels.Post, error) { return storedPost(), nil },
		markFailed: func(_ context.Context, _ string, in postsrepo.MarkSummaryFailedInput) (bool, error) {
			if !in.BaseUpdatedAt.Equal(base) {
				t.Errorf("base_updated_at = %v, want %v", in.BaseUpdatedAt, base)
			}
			return true, nil
		},
	}
	service := newPostServiceWithEvents(appliedPosts, &fakeTagRepository{}, events)
	applied, err := service.MarkSummaryFailed(ctx, "post-1", postservice.MarkSummaryFailedInput{BaseUpdatedAt: base})
	if err != nil || !applied {
		t.Fatalf("MarkSummaryFailed = (%v, %v), want (true, nil)", applied, err)
	}
	if len(events.appended) != 0 {
		t.Fatalf("appended events = %+v, want none", events.appended)
	}

	noopEvents := &fakeEventRepository{}
	noopPosts := &fakePostRepository{
		post:       func(_ context.Context, _ string) (postmodels.Post, error) { return storedPost(), nil },
		markFailed: func(_ context.Context, _ string, _ postsrepo.MarkSummaryFailedInput) (bool, error) { return false, nil },
	}
	noopService := newPostServiceWithEvents(noopPosts, &fakeTagRepository{}, noopEvents)
	applied, err = noopService.MarkSummaryFailed(ctx, "post-1", postservice.MarkSummaryFailedInput{BaseUpdatedAt: base})
	if err != nil || applied {
		t.Fatalf("MarkSummaryFailed redelivery = (%v, %v), want (false, nil)", applied, err)
	}
	if len(noopEvents.appended) != 0 {
		t.Errorf("appended events = %+v, want none on a no-op redelivery", noopEvents.appended)
	}

	missing := newPostServiceWithEvents(&fakePostRepository{}, &fakeTagRepository{}, &fakeEventRepository{})
	if _, err := missing.MarkSummaryFailed(ctx, "post-1", postservice.MarkSummaryFailedInput{BaseUpdatedAt: base}); err == nil {
		t.Error("MarkSummaryFailed on a missing post = nil error, want refusal")
	}
	if _, err := service.MarkSummaryFailed(ctx, "  ", postservice.MarkSummaryFailedInput{BaseUpdatedAt: base}); err == nil {
		t.Error("MarkSummaryFailed with a blank id = nil error, want a validation refusal")
	}
}

func TestUpdatePostErrorPaths(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("boom")
	existing := storedPost()
	newService := func(events *fakeEventRepository, posts *fakePostRepository) postservice.PostService {
		if posts.post == nil {
			posts.post = func(_ context.Context, _ string) (postmodels.Post, error) { return existing, nil }
		}
		return newPostServiceWithEvents(posts, &fakeTagRepository{}, events)
	}

	if _, err := newService(&fakeEventRepository{}, &fakePostRepository{}).UpdatePost(ctx, "author-1", "  ", postservice.UpdatePostInput{}); err == nil {
		t.Error("UpdatePost with a blank id = nil error, want a validation refusal")
	}
	if _, err := newService(&fakeEventRepository{}, &fakePostRepository{}).UpdatePost(ctx, "author-1", "post-1", postservice.UpdatePostInput{Title: strPtr("   ")}); err == nil {
		t.Error("UpdatePost with a blank title = nil error, want a validation refusal")
	}
	if _, err := newService(&fakeEventRepository{}, &fakePostRepository{}).UpdatePost(ctx, "author-1", "post-1", postservice.UpdatePostInput{Body: strPtr("   ")}); err == nil {
		t.Error("UpdatePost with a blank body = nil error, want a validation refusal")
	}
	longTag := strings.Repeat("a", tagmodels.MaxTagLen+1)
	if _, err := newService(&fakeEventRepository{}, &fakePostRepository{}).UpdatePost(ctx, "author-1", "post-1", postservice.UpdatePostInput{Tags: []string{longTag}}); err == nil {
		t.Error("UpdatePost with an oversized tag = nil error, want a validation refusal")
	}

	updateBoom := &fakePostRepository{update: func(_ context.Context, _, _ string, _ postsrepo.UpdateInput) (postmodels.Post, error) {
		return postmodels.Post{}, boom
	}}
	if _, err := newService(&fakeEventRepository{}, updateBoom).UpdatePost(ctx, "author-1", "post-1", postservice.UpdatePostInput{Title: strPtr("New")}); !errors.Is(err, boom) {
		t.Errorf("UpdatePost repo failure = %v, want boom", err)
	}

	appendBoom := &fakeEventRepository{appendFn: func(_ context.Context, _ eventmodels.OutboxEvent) (eventmodels.OutboxEvent, error) {
		return eventmodels.OutboxEvent{}, boom
	}}
	appendPosts := &fakePostRepository{update: func(_ context.Context, _, _ string, _ postsrepo.UpdateInput) (postmodels.Post, error) {
		return existing, nil
	}}
	if _, err := newService(appendBoom, appendPosts).UpdatePost(ctx, "author-1", "post-1", postservice.UpdatePostInput{Title: strPtr("New")}); !errors.Is(err, boom) {
		t.Errorf("UpdatePost append failure = %v, want boom", err)
	}

	seqBoom := &fakeEventRepository{seqErr: boom}
	if _, err := newService(seqBoom, appendPosts).UpdatePost(ctx, "author-1", "post-1", postservice.UpdatePostInput{Title: strPtr("New")}); !errors.Is(err, boom) {
		t.Errorf("UpdatePost seq failure = %v, want boom", err)
	}
}

func TestDeletePostErrorPaths(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("boom")
	existing := storedPost()
	newService := func(events *fakeEventRepository, posts *fakePostRepository) postservice.PostService {
		if posts.post == nil {
			posts.post = func(_ context.Context, _ string) (postmodels.Post, error) { return existing, nil }
		}
		return newPostServiceWithEvents(posts, &fakeTagRepository{}, events)
	}

	if err := newService(&fakeEventRepository{}, &fakePostRepository{}).DeletePost(ctx, "author-1", " "); err == nil {
		t.Error("DeletePost with a blank id = nil error, want a validation refusal")
	}

	fetchBoom := &fakePostRepository{post: func(_ context.Context, _ string) (postmodels.Post, error) { return postmodels.Post{}, boom }}
	if err := newService(&fakeEventRepository{}, fetchBoom).DeletePost(ctx, "author-1", "post-1"); !errors.Is(err, boom) {
		t.Errorf("DeletePost fetch failure = %v, want boom", err)
	}

	deleteBoom := &fakePostRepository{delete: func(_ context.Context, _, _ string) error { return boom }}
	if err := newService(&fakeEventRepository{}, deleteBoom).DeletePost(ctx, "author-1", "post-1"); !errors.Is(err, boom) {
		t.Errorf("DeletePost delete failure = %v, want boom", err)
	}

	if err := newService(&fakeEventRepository{seqErr: boom}, &fakePostRepository{}).DeletePost(ctx, "author-1", "post-1"); !errors.Is(err, boom) {
		t.Errorf("DeletePost seq failure = %v, want boom", err)
	}

	zeroSeq := int64(0)
	if err := newService(&fakeEventRepository{seqOverride: &zeroSeq}, &fakePostRepository{}).DeletePost(ctx, "author-1", "post-1"); err == nil {
		t.Error("DeletePost with a zero seq = nil error, want the tombstone refusal")
	}
}

func TestSetSummaryErrorPaths(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("boom")
	existing := storedPost()
	newService := func(posts *fakePostRepository) postservice.PostService {
		if posts.post == nil {
			posts.post = func(_ context.Context, _ string) (postmodels.Post, error) { return existing, nil }
		}
		return newPostServiceWithEvents(posts, &fakeTagRepository{}, &fakeEventRepository{})
	}

	if _, err := newService(&fakePostRepository{}).SetSummary(ctx, " ", postservice.SetSummaryInput{Summary: "s"}); err == nil {
		t.Error("SetSummary with a blank id = nil error, want a validation refusal")
	}

	fetchBoom := &fakePostRepository{post: func(_ context.Context, _ string) (postmodels.Post, error) { return postmodels.Post{}, boom }}
	if _, err := newService(fetchBoom).SetSummary(ctx, "post-1", postservice.SetSummaryInput{Summary: "s"}); !errors.Is(err, boom) {
		t.Errorf("SetSummary fetch failure = %v, want boom", err)
	}

	setBoom := &fakePostRepository{setSummary: func(_ context.Context, _ string, _ postsrepo.SetSummaryInput) (bool, error) { return false, boom }}
	if _, err := newService(setBoom).SetSummary(ctx, "post-1", postservice.SetSummaryInput{Summary: "s"}); !errors.Is(err, boom) {
		t.Errorf("SetSummary store failure = %v, want boom", err)
	}
}
