package router_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go.uber.org/zap"

	postmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/posts"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/content/internal/router"
	postsvc "github.com/kunalPisolkar24/topos/services/content/internal/services/posts"
)

type fakeRouterPostService struct {
	post      postmodels.Post
	setID     string
	setInput  postsvc.SetSummaryInput
	markID    string
	markInput postsvc.MarkSummaryFailedInput
}

var _ postsvc.PostService = (*fakeRouterPostService)(nil)

func (f *fakeRouterPostService) CreatePost(_ context.Context, _ string, _ postsvc.CreatePostInput) (postmodels.Post, error) {
	return f.post, nil
}

func (f *fakeRouterPostService) GetPost(_ context.Context, _ string) (postmodels.Post, error) {
	return f.post, nil
}

func (f *fakeRouterPostService) GetPostBySlug(_ context.Context, _ string) (postmodels.Post, error) {
	return f.post, nil
}

func (f *fakeRouterPostService) ListPosts(_ context.Context, _ postsvc.ListPostsInput) (postmodels.PostPage, error) {
	return postmodels.PostPage{Posts: []postmodels.Post{f.post}}, nil
}

func (f *fakeRouterPostService) ListPostsByAuthor(_ context.Context, _ string, _ postsvc.ListPostsInput) (postmodels.PostPage, error) {
	return postmodels.PostPage{Posts: []postmodels.Post{f.post}}, nil
}

func (f *fakeRouterPostService) ListPostsByTag(_ context.Context, _ string, _ postsvc.ListPostsInput) (postmodels.PostPage, error) {
	return postmodels.PostPage{Posts: []postmodels.Post{f.post}}, nil
}

func (f *fakeRouterPostService) GetPostsByIDs(_ context.Context, _ []string) ([]postmodels.Post, error) {
	return []postmodels.Post{f.post}, nil
}

func (f *fakeRouterPostService) UpdatePost(_ context.Context, _ string, _ string, _ postsvc.UpdatePostInput) (postmodels.Post, error) {
	return f.post, nil
}

func (f *fakeRouterPostService) DeletePost(_ context.Context, _ string, _ string) error { return nil }

func (f *fakeRouterPostService) SetSummary(_ context.Context, id string, in postsvc.SetSummaryInput) (bool, error) {
	f.setID = id
	f.setInput = in
	return true, nil
}

func (f *fakeRouterPostService) MarkSummaryFailed(_ context.Context, id string, in postsvc.MarkSummaryFailedInput) (bool, error) {
	f.markID = id
	f.markInput = in
	return true, nil
}

func postsServer(t *testing.T, service *fakeRouterPostService) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(router.New(router.Dependencies{
		APIKey:    testAPIKey,
		Posts:     service,
		Telemetry: observability.NullTelemetry{},
		Logger:    zap.NewNop(),
	}))
	t.Cleanup(srv.Close)
	return srv
}

func putPosts(t *testing.T, url, apiKey string, body any) (int, []byte) {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	req, err := http.NewRequest(http.MethodPut, url, bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		req.Header.Set("x-api-key", apiKey)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("put: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	var out bytes.Buffer
	if _, err := out.ReadFrom(resp.Body); err != nil {
		t.Fatalf("read response: %v", err)
	}
	return resp.StatusCode, out.Bytes()
}

func TestPostRoutesRequireAPIKey(t *testing.T) {
	now := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	service := &fakeRouterPostService{post: postmodels.Post{ID: "post-1", Title: "Hello", Body: "Body", Tags: []string{}, SummaryStatus: postmodels.SummaryStatusPending, CreatedAt: now, UpdatedAt: now}}
	srv := postsServer(t, service)
	base := map[string]any{"summary": "Generated.", "base_updated_at": now.Format(time.RFC3339)}

	for _, apiKey := range []string{"", "wrong-key-0123456789abcd"} {
		status, raw := getOutbox(t, srv.URL+"/api/v1/posts/post-1", apiKey)
		if status != http.StatusUnauthorized {
			t.Fatalf("apiKey %q get: status = %d, want 401: %s", apiKey, status, raw)
		}
		status, raw = putPosts(t, srv.URL+"/api/v1/posts/post-1/summary", apiKey, base)
		if status != http.StatusUnauthorized {
			t.Fatalf("apiKey %q put: status = %d, want 401: %s", apiKey, status, raw)
		}
		status, raw = postOutbox(t, srv.URL+"/api/v1/posts/post-1/summary/mark-failed", apiKey, map[string]any{"base_updated_at": now.Format(time.RFC3339)})
		if status != http.StatusUnauthorized {
			t.Fatalf("apiKey %q mark: status = %d, want 401: %s", apiKey, status, raw)
		}
	}
}

func TestPostRoutesServeWithAPIKey(t *testing.T) {
	now := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	service := &fakeRouterPostService{post: postmodels.Post{ID: "post-1", Title: "Hello", Body: "Body", Tags: []string{"go"}, SummaryStatus: postmodels.SummaryStatusPending, CreatedAt: now, UpdatedAt: now}}
	srv := postsServer(t, service)

	status, raw := getOutbox(t, srv.URL+"/api/v1/posts/post-1", testAPIKey)
	if status != http.StatusOK {
		t.Fatalf("get status = %d, want 200: %s", status, raw)
	}
	var got struct {
		ID            string `json:"id"`
		SummaryStatus string `json:"summary_status"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("decode get: %v", err)
	}
	if got.ID != "post-1" || got.SummaryStatus != "PENDING" {
		t.Fatalf("unexpected get response: %+v", got)
	}

	status, raw = putPosts(t, srv.URL+"/api/v1/posts/post-1/summary", testAPIKey, map[string]any{
		"summary": "Generated.", "base_updated_at": now.Format(time.RFC3339),
	})
	if status != http.StatusOK {
		t.Fatalf("put status = %d, want 200: %s", status, raw)
	}
	if service.setID != "post-1" || service.setInput.Summary != "Generated." || !service.setInput.BaseUpdatedAt.Equal(now) {
		t.Fatalf("unexpected set input: %q %+v", service.setID, service.setInput)
	}

	status, raw = postOutbox(t, srv.URL+"/api/v1/posts/post-1/summary/mark-failed", testAPIKey, map[string]any{
		"base_updated_at": now.Format(time.RFC3339),
	})
	if status != http.StatusOK {
		t.Fatalf("mark status = %d, want 200: %s", status, raw)
	}
	if service.markID != "post-1" || !service.markInput.BaseUpdatedAt.Equal(now) {
		t.Fatalf("unexpected mark input: %q %+v", service.markID, service.markInput)
	}
}
