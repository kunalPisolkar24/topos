package content_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/clients"
	contentclient "github.com/kunalPisolkar24/topos/services/workers/internal/platform/clients/content"
)

func newContentClient(t *testing.T, handler http.HandlerFunc) *contentclient.Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return contentclient.New(contentclient.Dependencies{
		BaseURL: srv.URL,
		APIKey:  "content-api-key-0123456789",
	})
}

func TestGetPost(t *testing.T) {
	client := newContentClient(t, func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodGet || req.URL.Path != "/api/v1/posts/post-1" {
			t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
		}
		if got := req.Header.Get("x-api-key"); got != "content-api-key-0123456789" {
			t.Errorf("x-api-key = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"post-1","title":"Hello","body":"Body","summary":"Stored.","summary_status":"COMPLETED","created_at":"2026-12-27T10:00:00Z","updated_at":"2026-12-27T11:00:00Z"}`))
	})

	post, err := client.GetPost(context.Background(), "post-1")
	if err != nil {
		t.Fatalf("GetPost: %v", err)
	}
	if post.ID != "post-1" || post.Title != "Hello" || post.Summary != "Stored." ||
		post.SummaryStatus != "COMPLETED" || post.Tags == nil || len(post.Tags) != 0 {
		t.Fatalf("unexpected post: %+v", post)
	}
	if !post.UpdatedAt.Equal(time.Date(2026, 12, 27, 11, 0, 0, 0, time.UTC)) {
		t.Fatalf("updated_at = %v", post.UpdatedAt)
	}
}

func TestGetPostNotFoundIsTypedError(t *testing.T) {
	client := newContentClient(t, func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"code":"NOT_FOUND","message":"not found"}`))
	})

	_, err := client.GetPost(context.Background(), "missing")
	var clientErr *clients.Error
	if !errors.As(err, &clientErr) {
		t.Fatalf("err = %v, want *clients.Error", err)
	}
	if clientErr.StatusCode != http.StatusNotFound || clientErr.Service != "content" {
		t.Fatalf("unexpected error: %+v", clientErr)
	}
}

func TestSetSummary(t *testing.T) {
	base := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	client := newContentClient(t, func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodPut || req.URL.Path != "/api/v1/posts/post-1/summary" {
			t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
			return
		}
		raw, _ := io.ReadAll(req.Body)
		var body struct {
			Summary       string    `json:"summary"`
			BaseUpdatedAt time.Time `json:"base_updated_at"`
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Errorf("decode body: %v", err)
			return
		}
		if body.Summary != "Generated." || !body.BaseUpdatedAt.Equal(base) {
			t.Errorf("unexpected body: %+v", body)
			return
		}
		_, _ = w.Write([]byte(`{"id":"post-1","applied":true}`))
	})

	applied, err := client.SetSummary(context.Background(), "post-1", "Generated.", base)
	if err != nil {
		t.Fatalf("SetSummary: %v", err)
	}
	if !applied {
		t.Fatal("applied = false, want true")
	}
}

func TestMarkSummaryFailed(t *testing.T) {
	base := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	client := newContentClient(t, func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodPost || req.URL.Path != "/api/v1/posts/post-1/summary/mark-failed" {
			t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
			return
		}
		_, _ = w.Write([]byte(`{"id":"post-1","applied":false}`))
	})

	applied, err := client.MarkSummaryFailed(context.Background(), "post-1", base)
	if err != nil {
		t.Fatalf("MarkSummaryFailed: %v", err)
	}
	if applied {
		t.Fatal("applied = true, want false")
	}
}

func TestUnavailableIsNotTypedError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {}))
	url := srv.URL
	srv.Close()
	client := contentclient.New(contentclient.Dependencies{BaseURL: url, APIKey: "content-api-key-0123456789"})

	_, err := client.GetPost(context.Background(), "post-1")
	if err == nil {
		t.Fatal("GetPost to a closed server = nil error, want refusal")
	}
	var clientErr *clients.Error
	if errors.As(err, &clientErr) {
		t.Fatalf("err = %v, want a transport error, not *clients.Error", err)
	}
}

func TestOversizedResponseIsRefused(t *testing.T) {
	client := newContentClient(t, func(w http.ResponseWriter, req *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("a", (2<<20)+1)))
	})

	_, err := client.GetPost(context.Background(), "post-1")
	if err == nil || !strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("err = %v, want an exceeds refusal", err)
	}
}

func TestSetSummaryServerError(t *testing.T) {
	client := newContentClient(t, func(w http.ResponseWriter, req *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"code":"UNAVAILABLE","message":"down"}`))
	})

	_, err := client.SetSummary(context.Background(), "post-1", "Generated.", time.Now())
	var clientErr *clients.Error
	if !errors.As(err, &clientErr) || clientErr.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("err = %v, want typed 503", err)
	}
	if !strings.Contains(clientErr.Error(), "content:") {
		t.Fatalf("error string = %q, want service prefix", clientErr.Error())
	}
}

func TestSetSummaryDecodeError(t *testing.T) {
	client := newContentClient(t, func(w http.ResponseWriter, req *http.Request) {
		_, _ = w.Write([]byte(`not-json`))
	})

	_, err := client.SetSummary(context.Background(), "post-1", "Generated.", time.Now())
	if err == nil || !strings.Contains(err.Error(), "decode") {
		t.Fatalf("err = %v, want decode refusal", err)
	}
}

func TestMarkSummaryFailedServerError(t *testing.T) {
	client := newContentClient(t, func(w http.ResponseWriter, req *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"code":"INTERNAL","message":"down"}`))
	})

	_, err := client.MarkSummaryFailed(context.Background(), "post-1", time.Now())
	var clientErr *clients.Error
	if !errors.As(err, &clientErr) || clientErr.StatusCode != http.StatusInternalServerError {
		t.Fatalf("err = %v, want typed 500", err)
	}
}

func TestBadBaseURLFailsBuild(t *testing.T) {
	client := contentclient.New(contentclient.Dependencies{BaseURL: "://bad", APIKey: "content-api-key-0123456789"})

	_, err := client.GetPost(context.Background(), "post-1")
	if err == nil {
		t.Fatal("GetPost with a bad base URL = nil error, want refusal")
	}
}
