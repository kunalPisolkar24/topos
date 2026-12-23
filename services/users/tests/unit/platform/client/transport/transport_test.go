package transport_test

import (
	"net/http"
	"testing"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/transport"
)

func TestNewClientSchemes(t *testing.T) {
	httpsClient, err := transport.NewClient("https://example.com")
	if err != nil {
		t.Fatalf("https: %v", err)
	}
	if httpsClient.Transport != nil {
		t.Fatalf("https client transport = %T, want default (nil)", httpsClient.Transport)
	}

	httpClient, err := transport.NewClient("http://127.0.0.1:8090")
	if err != nil {
		t.Fatalf("http: %v", err)
	}
	if httpClient.Transport == nil {
		t.Fatal("http client transport = nil, want h2c transport")
	}

	for _, raw := range []string{"ftp://example.com", "example.com", "http://[::1"} {
		if _, err := transport.NewClient(raw); err == nil {
			t.Errorf("NewClient(%q) succeeded, want error", raw)
		}
	}
}

func TestCloseIdleConnections(t *testing.T) {
	transport.CloseIdleConnections(nil)
	transport.CloseIdleConnections(&http.Client{})
}
