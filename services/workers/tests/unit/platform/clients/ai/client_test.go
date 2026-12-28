package ai_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/clients"
	aiclient "github.com/kunalPisolkar24/topos/services/workers/internal/platform/clients/ai"
)

func newAIClient(t *testing.T, handler http.HandlerFunc) *aiclient.Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return aiclient.New(aiclient.Dependencies{
		BaseURL: srv.URL,
		APIKey:  "ai-api-key-0123456789abcde",
	})
}

func TestCreateSummary(t *testing.T) {
	client := newAIClient(t, func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodPost || req.URL.Path != "/api/v1/ai/summary" {
			t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
			return
		}
		if got := req.Header.Get("x-api-key"); got != "ai-api-key-0123456789abcde" {
			t.Errorf("x-api-key = %q", got)
		}
		raw, _ := io.ReadAll(req.Body)
		var body struct {
			Text string `json:"text"`
		}
		if err := json.Unmarshal(raw, &body); err != nil || body.Text != "Some body text" {
			t.Errorf("unexpected body: %s err %v", raw, err)
			return
		}
		_, _ = w.Write([]byte(`{"summary":"A summary."}`))
	})

	summary, err := client.CreateSummary(context.Background(), "Some body text")
	if err != nil {
		t.Fatalf("CreateSummary: %v", err)
	}
	if summary != "A summary." {
		t.Fatalf("summary = %q, want A summary.", summary)
	}
}

func TestCreateSummaryUnprocessableIsTypedError(t *testing.T) {
	client := newAIClient(t, func(w http.ResponseWriter, req *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"detail":"content rejected by provider"}`))
	})

	_, err := client.CreateSummary(context.Background(), "text")
	var clientErr *clients.Error
	if !errors.As(err, &clientErr) || clientErr.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("err = %v, want typed 422", err)
	}
}

func TestCreateSummaryDecodeError(t *testing.T) {
	client := newAIClient(t, func(w http.ResponseWriter, req *http.Request) {
		_, _ = w.Write([]byte(`not-json`))
	})

	_, err := client.CreateSummary(context.Background(), "text")
	if err == nil {
		t.Fatal("CreateSummary with a malformed body = nil error, want refusal")
	}
}

func TestIndexPost(t *testing.T) {
	created := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	client := newAIClient(t, func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodPut || req.URL.Path != "/api/v1/ai/posts/post-1" {
			t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
			return
		}
		if got := req.Header.Get("Idempotency-Key"); got != "evt-9" {
			t.Errorf("Idempotency-Key = %q, want evt-9", got)
			return
		}
		raw, _ := io.ReadAll(req.Body)
		var body struct {
			Title     string    `json:"title"`
			Body      string    `json:"body"`
			Summary   string    `json:"summary"`
			Tags      []string  `json:"tags"`
			CreatedAt time.Time `json:"created_at"`
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Errorf("decode body: %v", err)
			return
		}
		if body.Title != "Hello" || body.Body != "Body" || body.Summary != "Stored." ||
			len(body.Tags) != 1 || body.Tags[0] != "go" || !body.CreatedAt.Equal(created) {
			t.Errorf("unexpected body: %+v", body)
			return
		}
		_, _ = w.Write([]byte(`{}`))
	})

	err := client.IndexPost(context.Background(), aiclient.IndexInput{
		PostID:    "post-1",
		Title:     "Hello",
		Body:      "Body",
		Summary:   "Stored.",
		Tags:      []string{"go"},
		CreatedAt: created,
	}, "evt-9")
	if err != nil {
		t.Fatalf("IndexPost: %v", err)
	}
}

func TestIndexPostConflictIsTypedError(t *testing.T) {
	client := newAIClient(t, func(w http.ResponseWriter, req *http.Request) {
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"detail":"post indexing already in progress"}`))
	})

	err := client.IndexPost(context.Background(), aiclient.IndexInput{PostID: "post-1"}, "evt-9")
	var clientErr *clients.Error
	if !errors.As(err, &clientErr) || clientErr.StatusCode != http.StatusConflict {
		t.Fatalf("err = %v, want typed 409", err)
	}
}

func TestRecordInteraction(t *testing.T) {
	client := newAIClient(t, func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodPost || req.URL.Path != "/api/v1/ai/users/user-1/interactions" {
			t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
			return
		}
		if got := req.Header.Get("x-api-key"); got != "ai-api-key-0123456789abcde" {
			t.Errorf("x-api-key = %q", got)
		}
		if got := req.Header.Get("Idempotency-Key"); got != "evt-11" {
			t.Errorf("Idempotency-Key = %q, want evt-11", got)
			return
		}
		raw, _ := io.ReadAll(req.Body)
		var body struct {
			PostID string `json:"post_id"`
			Kind   string `json:"kind"`
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Errorf("decode body: %v", err)
			return
		}
		if body.PostID != "post-1" || body.Kind != "save" {
			t.Errorf("unexpected body: %+v", body)
			return
		}
		_, _ = w.Write([]byte(`{}`))
	})

	err := client.RecordInteraction(context.Background(), aiclient.InteractionInput{
		UserID: "user-1",
		PostID: "post-1",
		Kind:   "save",
	}, "evt-11")
	if err != nil {
		t.Fatalf("RecordInteraction: %v", err)
	}
}

func TestRecordInteractionConflictIsTypedError(t *testing.T) {
	client := newAIClient(t, func(w http.ResponseWriter, req *http.Request) {
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"detail":"post not indexed yet"}`))
	})

	err := client.RecordInteraction(context.Background(), aiclient.InteractionInput{
		UserID: "user-1",
		PostID: "post-1",
		Kind:   "view",
	}, "evt-12")
	var clientErr *clients.Error
	if !errors.As(err, &clientErr) || clientErr.StatusCode != http.StatusConflict {
		t.Fatalf("err = %v, want typed 409", err)
	}
}

func TestDeletePost(t *testing.T) {
	client := newAIClient(t, func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodDelete || req.URL.Path != "/api/v1/ai/posts/post-1" {
			t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
			return
		}
		if got := req.Header.Get("Idempotency-Key"); got != "evt-10" {
			t.Errorf("Idempotency-Key = %q, want evt-10", got)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	if err := client.DeletePost(context.Background(), "post-1", "evt-10"); err != nil {
		t.Fatalf("DeletePost: %v", err)
	}
}
