package ai_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/clients/ai"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability"
)

func TestNewPostsToAIService(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/ai/post-index-events/cleanup" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.Header.Get("x-api-key") != "local-dev-api-key-16-chars" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = io.WriteString(w, `{"deleted":1}`)
	}))
	defer server.Close()

	client := ai.New(ai.Dependencies{BaseURL: server.URL, APIKey: "local-dev-api-key-16-chars", Telemetry: observability.NullTelemetry{}})
	raw, err := client.Post(context.Background(), "/api/v1/ai/post-index-events/cleanup", struct{}{})
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `{"deleted":1}` {
		t.Fatalf("unexpected response: %s", raw)
	}
	if _, err := client.Post(context.Background(), "/elsewhere", struct{}{}); err == nil || !strings.HasPrefix(err.Error(), "ai:") {
		t.Fatalf("expected an ai-prefixed error, got %v", err)
	}
}
