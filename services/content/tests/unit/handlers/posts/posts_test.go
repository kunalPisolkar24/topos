package posts_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	posthandlers "github.com/kunalPisolkar24/topos/services/content/internal/handlers/posts"
	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	postmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/posts"
	postsvc "github.com/kunalPisolkar24/topos/services/content/internal/services/posts"
)

type fakePostService struct {
	post        postmodels.Post
	getErr      error
	setApplied  bool
	setErr      error
	setID       string
	setInput    postsvc.SetSummaryInput
	markApplied bool
	markErr     error
	markID      string
	markInput   postsvc.MarkSummaryFailedInput
}

var _ postsvc.PostService = (*fakePostService)(nil)

func (f *fakePostService) CreatePost(_ context.Context, _ string, _ postsvc.CreatePostInput) (postmodels.Post, error) {
	return f.post, nil
}

func (f *fakePostService) GetPost(_ context.Context, id string) (postmodels.Post, error) {
	if f.getErr != nil {
		return postmodels.Post{}, f.getErr
	}
	if id != f.post.ID {
		return postmodels.Post{}, models.ErrNotFound
	}
	return f.post, nil
}

func (f *fakePostService) GetPostBySlug(_ context.Context, _ string) (postmodels.Post, error) {
	return f.post, nil
}

func (f *fakePostService) ListPosts(_ context.Context, _ postsvc.ListPostsInput) (postmodels.PostPage, error) {
	return postmodels.PostPage{Posts: []postmodels.Post{f.post}}, nil
}

func (f *fakePostService) ListPostsByAuthor(_ context.Context, _ string, _ postsvc.ListPostsInput) (postmodels.PostPage, error) {
	return postmodels.PostPage{Posts: []postmodels.Post{f.post}}, nil
}

func (f *fakePostService) ListPostsByTag(_ context.Context, _ string, _ postsvc.ListPostsInput) (postmodels.PostPage, error) {
	return postmodels.PostPage{Posts: []postmodels.Post{f.post}}, nil
}

func (f *fakePostService) GetPostsByIDs(_ context.Context, _ []string) ([]postmodels.Post, error) {
	return []postmodels.Post{f.post}, nil
}

func (f *fakePostService) UpdatePost(_ context.Context, _ string, _ string, _ postsvc.UpdatePostInput) (postmodels.Post, error) {
	return f.post, nil
}

func (f *fakePostService) DeletePost(_ context.Context, _ string, _ string) error { return nil }

func (f *fakePostService) SetSummary(_ context.Context, id string, in postsvc.SetSummaryInput) (bool, error) {
	f.setID = id
	f.setInput = in
	return f.setApplied, f.setErr
}

func (f *fakePostService) MarkSummaryFailed(_ context.Context, id string, in postsvc.MarkSummaryFailedInput) (bool, error) {
	f.markID = id
	f.markInput = in
	return f.markApplied, f.markErr
}

func newServer(t *testing.T, service postsvc.PostService) *httptest.Server {
	t.Helper()
	rest := posthandlers.NewREST(service)
	r := gin.New()
	r.GET("/api/v1/posts/:id", rest.Get)
	r.PUT("/api/v1/posts/:id/summary", rest.SetSummary)
	r.POST("/api/v1/posts/:id/summary/mark-failed", rest.MarkSummaryFailed)
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv
}

func doJSON(t *testing.T, method, url string, body any) (int, []byte) {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		reader = bytes.NewReader(raw)
	} else {
		reader = bytes.NewReader(nil)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	var out bytes.Buffer
	if _, err := out.ReadFrom(resp.Body); err != nil {
		t.Fatalf("read response: %v", err)
	}
	return resp.StatusCode, out.Bytes()
}

func samplePost() postmodels.Post {
	now := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	return postmodels.Post{
		ID:            "post-1",
		Title:         "Hello",
		Body:          "Body text",
		Slug:          "hello-1",
		AuthorID:      "author-1",
		Tags:          []string{"go"},
		SummaryStatus: postmodels.SummaryStatusPending,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
}

func TestGetMapsPost(t *testing.T) {
	srv := newServer(t, &fakePostService{post: samplePost()})

	status, raw := doJSON(t, http.MethodGet, srv.URL+"/api/v1/posts/post-1", nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", status, raw)
	}
	var resp struct {
		ID            string   `json:"id"`
		Title         string   `json:"title"`
		Body          string   `json:"body"`
		Tags          []string `json:"tags"`
		Summary       string   `json:"summary"`
		SummaryStatus string   `json:"summary_status"`
		CreatedAt     string   `json:"created_at"`
		UpdatedAt     string   `json:"updated_at"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.ID != "post-1" || resp.Title != "Hello" || resp.Body != "Body text" ||
		len(resp.Tags) != 1 || resp.Tags[0] != "go" || resp.Summary != "" ||
		resp.SummaryStatus != "PENDING" || resp.CreatedAt != "2026-12-27T10:00:00Z" ||
		resp.UpdatedAt != "2026-12-27T10:00:00Z" {
		t.Fatalf("unexpected post: %+v", resp)
	}
}

func TestGetMissingIsNotFound(t *testing.T) {
	srv := newServer(t, &fakePostService{post: samplePost()})

	status, raw := doJSON(t, http.MethodGet, srv.URL+"/api/v1/posts/missing", nil)
	if status != http.StatusNotFound {
		t.Fatalf("status = %d, want 404: %s", status, raw)
	}
	var body struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(raw, &body); err != nil || body.Code != "NOT_FOUND" {
		t.Fatalf("code = %q err = %v, want NOT_FOUND", body.Code, err)
	}
}

func TestSetSummaryPassesInputAndReturnsApplied(t *testing.T) {
	base := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	fake := &fakePostService{post: samplePost(), setApplied: true}
	srv := newServer(t, fake)

	status, raw := doJSON(t, http.MethodPut, srv.URL+"/api/v1/posts/post-1/summary", map[string]any{
		"summary": "Generated.", "base_updated_at": base.Format(time.RFC3339),
	})
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", status, raw)
	}
	var resp struct {
		ID      string `json:"id"`
		Applied bool   `json:"applied"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.ID != "post-1" || !resp.Applied {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if fake.setID != "post-1" || fake.setInput.Summary != "Generated." || !fake.setInput.BaseUpdatedAt.Equal(base) {
		t.Fatalf("unexpected set input: %q %+v", fake.setID, fake.setInput)
	}
}

func TestSetSummaryNotAppliedIsStillOK(t *testing.T) {
	fake := &fakePostService{post: samplePost(), setApplied: false}
	srv := newServer(t, fake)

	status, raw := doJSON(t, http.MethodPut, srv.URL+"/api/v1/posts/post-1/summary", map[string]any{
		"summary": "Generated.", "base_updated_at": "2026-12-27T10:00:00Z",
	})
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", status, raw)
	}
	var resp struct {
		Applied bool `json:"applied"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Applied {
		t.Fatalf("applied = true, want false: %+v", resp)
	}
}

func TestSetSummaryConflictIsPreconditionFailed(t *testing.T) {
	fake := &fakePostService{post: samplePost(), setErr: fmt.Errorf("%w: stale summary base for post post-1", models.ErrConflict)}
	srv := newServer(t, fake)

	status, raw := doJSON(t, http.MethodPut, srv.URL+"/api/v1/posts/post-1/summary", map[string]any{
		"summary": "Generated.", "base_updated_at": "2026-12-27T10:00:00Z",
	})
	if status != http.StatusPreconditionFailed {
		t.Fatalf("status = %d, want 412: %s", status, raw)
	}
	var body struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(raw, &body); err != nil || body.Code != "FAILED_PRECONDITION" {
		t.Fatalf("code = %q err = %v, want FAILED_PRECONDITION", body.Code, err)
	}
}

func TestMarkSummaryFailedPassesInputAndReturnsApplied(t *testing.T) {
	base := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	fake := &fakePostService{post: samplePost(), markApplied: true}
	srv := newServer(t, fake)

	status, raw := doJSON(t, http.MethodPost, srv.URL+"/api/v1/posts/post-1/summary/mark-failed", map[string]any{
		"base_updated_at": base.Format(time.RFC3339),
	})
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", status, raw)
	}
	var resp struct {
		ID      string `json:"id"`
		Applied bool   `json:"applied"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.ID != "post-1" || !resp.Applied {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if fake.markID != "post-1" || !fake.markInput.BaseUpdatedAt.Equal(base) {
		t.Fatalf("unexpected mark input: %q %+v", fake.markID, fake.markInput)
	}
}

func TestMarkSummaryFailedConflictIsPreconditionFailed(t *testing.T) {
	fake := &fakePostService{post: samplePost(), markErr: fmt.Errorf("%w: stale summary base for post post-1", models.ErrConflict)}
	srv := newServer(t, fake)

	status, raw := doJSON(t, http.MethodPost, srv.URL+"/api/v1/posts/post-1/summary/mark-failed", map[string]any{
		"base_updated_at": "2026-12-27T10:00:00Z",
	})
	if status != http.StatusPreconditionFailed {
		t.Fatalf("status = %d, want 412: %s", status, raw)
	}
}

func TestMalformedJSONIsBadRequest(t *testing.T) {
	srv := newServer(t, &fakePostService{post: samplePost()})

	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodPut, "/api/v1/posts/post-1/summary"},
		{http.MethodPost, "/api/v1/posts/post-1/summary/mark-failed"},
	} {
		req, err := http.NewRequest(tc.method, srv.URL+tc.path, bytes.NewReader([]byte("{")))
		if err != nil {
			t.Fatalf("new request: %v", err)
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("do: %v", err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("%s %s: status = %d, want 400", tc.method, tc.path, resp.StatusCode)
		}
	}
}

func TestNilServiceIsUnimplemented(t *testing.T) {
	srv := newServer(t, nil)

	status, _ := doJSON(t, http.MethodGet, srv.URL+"/api/v1/posts/post-1", nil)
	if status != http.StatusNotImplemented {
		t.Fatalf("get status = %d, want 501", status)
	}

	status, _ = doJSON(t, http.MethodPut, srv.URL+"/api/v1/posts/post-1/summary", map[string]any{
		"summary": "Generated.", "base_updated_at": "2026-12-27T10:00:00Z",
	})
	if status != http.StatusNotImplemented {
		t.Fatalf("set status = %d, want 501", status)
	}

	status, _ = doJSON(t, http.MethodPost, srv.URL+"/api/v1/posts/post-1/summary/mark-failed", map[string]any{
		"base_updated_at": "2026-12-27T10:00:00Z",
	})
	if status != http.StatusNotImplemented {
		t.Fatalf("mark status = %d, want 501", status)
	}
}
