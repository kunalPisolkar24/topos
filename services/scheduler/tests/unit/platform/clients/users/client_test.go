package users_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/clients/users"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability"
)

func TestNewPostsToUsersService(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/sessions/cleanup" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = io.WriteString(w, `{"deleted":1}`)
	}))
	defer server.Close()

	client := users.New(users.Dependencies{BaseURL: server.URL, APIKey: "local-dev-api-key-16-chars", Telemetry: observability.NullTelemetry{}})
	raw, err := client.Post(context.Background(), "/api/v1/sessions/cleanup", struct{}{})
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `{"deleted":1}` {
		t.Fatalf("unexpected response: %s", raw)
	}
	if _, err := client.Post(context.Background(), "/elsewhere", struct{}{}); err == nil || !strings.HasPrefix(err.Error(), "users:") {
		t.Fatalf("expected a users-prefixed error, got %v", err)
	}
}
