package content_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/clients/content"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability"
)

func TestNewPostsToContentService(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/outbox/claim" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = io.WriteString(w, `{"events":[]}`)
	}))
	defer server.Close()

	client := content.New(content.Dependencies{BaseURL: server.URL, APIKey: "local-dev-api-key-16-chars", Telemetry: observability.NullTelemetry{}})
	raw, err := client.Post(context.Background(), "/api/v1/outbox/claim", struct{}{})
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `{"events":[]}` {
		t.Fatalf("unexpected response: %s", raw)
	}
	if _, err := client.Post(context.Background(), "/elsewhere", struct{}{}); err == nil || !strings.HasPrefix(err.Error(), "content:") {
		t.Fatalf("expected a content-prefixed error, got %v", err)
	}
}
