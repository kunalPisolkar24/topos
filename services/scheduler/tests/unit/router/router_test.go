package router_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/router"
)

func TestProbes(t *testing.T) {
	engine := router.New(router.Dependencies{Telemetry: observability.NullTelemetry{}})
	for path, want := range map[string]string{
		"/api/v1/health": `{"status":"ok"}`,
		"/api/v1/ready":  `{"status":"ready"}`,
	} {
		response := httptest.NewRecorder()
		engine.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusOK || response.Body.String() != want {
			t.Fatalf("%s: status %d body %q", path, response.Code, response.Body.String())
		}
	}
}

func TestNewWithNilDependencies(t *testing.T) {
	engine := router.New(router.Dependencies{})
	for _, path := range []string{"/api/v1/health", "/api/v1/ready"} {
		response := httptest.NewRecorder()
		engine.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusOK {
			t.Fatalf("%s: status %d, want 200 with nil dependencies", path, response.Code)
		}
	}
}
