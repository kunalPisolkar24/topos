package utils_test

import (
	"net/http"
	"testing"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/clients/utils"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability"
)

func TestProcedureOf(t *testing.T) {
	for path, want := range map[string]string{
		"/api/v1/sessions/cleanup": "cleanup",
		"/api/v1/outbox/claim":     "claim",
		"claim":                    "claim",
		"/job":                     "job",
		"/":                        "",
		"/api/v1/outbox/":          "",
		"":                         "",
	} {
		if got := utils.ProcedureOf(path); got != want {
			t.Errorf("ProcedureOf(%q) = %q, want %q", path, got, want)
		}
	}
}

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
