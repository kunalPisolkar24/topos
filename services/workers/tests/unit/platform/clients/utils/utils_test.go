package utils_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/clients/utils"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/observability"
)

func TestErrorCodeOf(t *testing.T) {
	for raw, want := range map[string]observability.DownstreamCode{
		`{"code":"unavailable"}`:       observability.DownstreamUnavailable,
		`{"code":"UNAUTHENTICATED"}`:   observability.DownstreamCode("UNAUTHENTICATED"),
		`{"code":""}`:                  observability.DownstreamError,
		`{"message":"down"}`:           observability.DownstreamError,
		"denied":                       observability.DownstreamError,
		"":                             observability.DownstreamError,
		`{"code":123}`:                 observability.DownstreamError,
		`{"code":"unavailable","x":1}`: observability.DownstreamUnavailable,
	} {
		if got := utils.ErrorCodeOf([]byte(raw)); got != want {
			t.Errorf("ErrorCodeOf(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestNewHTTPClient(t *testing.T) {
	client := utils.NewHTTPClient()
	if client == nil {
		t.Fatal("NewHTTPClient must return a client")
	}
	transport, ok := client.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("transport = %T, want *http.Transport", client.Transport)
	}
	if transport == http.DefaultTransport {
		t.Fatal("transport must be a clone, not the shared default")
	}
	if transport.MaxIdleConnsPerHost != 4 {
		t.Fatalf("MaxIdleConnsPerHost = %d, want 4", transport.MaxIdleConnsPerHost)
	}
}

func TestDecodeResponse(t *testing.T) {
	var target struct {
		Summary string `json:"summary"`
	}
	if err := utils.DecodeResponse([]byte(`{"summary":"ready"}`), "ai", "summary", &target); err != nil {
		t.Fatal(err)
	}
	if target.Summary != "ready" {
		t.Fatalf("decoded summary = %q, want ready", target.Summary)
	}
	err := utils.DecodeResponse([]byte(`{`), "content", "get post", &target)
	if err == nil {
		t.Fatal("DecodeResponse of malformed JSON succeeded, want error")
	}
	if want := "content: decode get post response: "; !strings.HasPrefix(err.Error(), want) {
		t.Fatalf("DecodeResponse error = %q, want prefix %q", err.Error(), want)
	}
}
