package observability_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	otelobs "github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability/otel"
)

// TestWireInstrumentsEngine is the regression test for Wire silently
// no-oping when the instrumentation method could not satisfy the seam
// interface across packages.
func TestWireInstrumentsEngine(t *testing.T) {
	var mu sync.Mutex
	hits := map[string]int{}
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		hits[req.URL.Path]++
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(receiver.Close)

	telemetry, _, err := otelobs.Boot(otelobs.Config{
		Endpoint:       receiver.URL,
		LicenseKey:     "unit-test-license-key-16",
		ServiceName:    "users-test",
		ServiceVersion: "1.2.3",
		SampleRatio:    1.0,
	})
	if err != nil {
		t.Fatalf("Boot: %v", err)
	}

	engine := gin.New()
	observability.Wire(telemetry, engine)
	engine.GET("/v1/ping", func(c *gin.Context) { c.Status(http.StatusOK) })
	engine.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/v1/ping", nil))

	if err := telemetry.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if hits["/v1/traces"] == 0 {
		t.Fatalf("receiver got no trace payloads; Wire did not instrument the engine (hits=%v)", hits)
	}
}
