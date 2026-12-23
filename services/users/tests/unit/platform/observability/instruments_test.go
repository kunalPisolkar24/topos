package observability_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"go.uber.org/zap"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	otelobs "github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability/otel"
)

type otlpReceiver struct {
	mu     sync.Mutex
	bodies map[string][][]byte
}

func (r *otlpReceiver) handler() http.Handler {
	mux := http.NewServeMux()
	for _, path := range []string{"/v1/traces", "/v1/metrics", "/v1/logs"} {
		mux.HandleFunc(path, func(w http.ResponseWriter, req *http.Request) {
			body, err := io.ReadAll(req.Body)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if req.Header.Get("Content-Encoding") == "gzip" {
				reader, gerr := gzip.NewReader(bytes.NewReader(body))
				if gerr == nil {
					if plain, rerr := io.ReadAll(reader); rerr == nil {
						body = plain
					}
					_ = reader.Close()
				}
			}
			r.mu.Lock()
			r.bodies[req.URL.Path] = append(r.bodies[req.URL.Path], body)
			r.mu.Unlock()
			w.WriteHeader(http.StatusOK)
		})
	}
	return mux
}

func (r *otlpReceiver) payloadText(path string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var builder strings.Builder
	for _, body := range r.bodies[path] {
		builder.Write(body)
	}
	return builder.String()
}

func TestInstrumentsExportToReceiver(t *testing.T) {
	receiver := &otlpReceiver{bodies: map[string][][]byte{}}
	server := httptest.NewServer(receiver.handler())
	defer server.Close()

	telemetry, logger, err := otelobs.Boot(otelobs.Config{
		Endpoint:       server.URL,
		LicenseKey:     "unit-test-license-key-16",
		ServiceName:    "users-test",
		ServiceVersion: "test",
		SampleRatio:    1.0,
	})
	if err != nil {
		t.Fatalf("Boot: %v", err)
	}

	ctx, end := telemetry.TrackRPC(context.Background(), "/users.v1.AuthService/Login")
	_ = ctx
	end(observability.RPCStatusOK)

	_, endErr := telemetry.TrackRPC(context.Background(), "Login")
	endErr(observability.RPCStatus("not_found"))

	telemetry.RecordRPC("/users.v1.AuthService/Login", observability.RPCStatusOK, time.Millisecond)
	telemetry.RecordRPC("/users.v1.UserService/GetMe", observability.RPCStatus("not_found"), time.Millisecond)
	telemetry.RecordCacheOp(observability.CacheOperationUserGet, observability.CacheHit, time.Millisecond)
	telemetry.RecordDatastoreOp("GetUserByID", observability.DatastoreOK, time.Millisecond)
	telemetry.RecordRateLimitRefusal("write")
	telemetry.RecordAuthRefusal(observability.AuthRefusalAPIKey)
	telemetry.RecordDownstream(observability.DownstreamInference, "Detect", "ok", time.Millisecond)
	telemetry.RecordUsageRefusal()
	telemetry.RecordPaymentEventOutcome("ignored")
	telemetry.RecordUsageCharge(true)
	telemetry.RecordUsageCharge(false)
	logger.Info("instruments test marker", zap.String("component", "instruments-test"))
	logger.Info("grouped marker", zap.String("probe", "grouped"))

	if err := telemetry.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}

	metrics := receiver.payloadText("/v1/metrics")
	for _, name := range []string{
		"users_rpc_requests_total", "users_rpc_errors_total", "users_rpc_duration_seconds",
		"users_cache_operations_total", "users_cache_operation_duration_seconds",
		"users_datastore_operations_total", "users_datastore_operation_duration_seconds",
		"users_rate_limit_refusals_total", "users_auth_refusals_total",
		"users_downstream_requests_total", "users_downstream_duration_seconds",
		"users_usage_limit_refusals_total", "users_usage_charges_total", "users_payment_events_total",
	} {
		if !strings.Contains(metrics, name) {
			t.Errorf("metrics payload missing %s", name)
		}
	}
	if traces := receiver.payloadText("/v1/traces"); !strings.Contains(traces, "users.v1.AuthService/Login") {
		t.Errorf("traces payload missing Login span (got %d bytes)", len(traces))
	}
	if logs := receiver.payloadText("/v1/logs"); len(logs) == 0 {
		t.Error("no log payloads exported")
	}
}

func TestBootWithEndpointDefaults(t *testing.T) {
	receiver := &otlpReceiver{bodies: map[string][][]byte{}}
	server := httptest.NewServer(receiver.handler())
	defer server.Close()

	telemetry, _, err := otelobs.Boot(otelobs.Config{
		Endpoint:   server.URL,
		LicenseKey: "unit-test-license-key-16",
	})
	if err != nil {
		t.Fatalf("Boot: %v", err)
	}
	telemetry.RecordRPC("Login", observability.RPCStatusOK, time.Millisecond)
	if err := telemetry.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
	if got := receiver.payloadText("/v1/metrics"); !strings.Contains(got, "users_rpc_requests_total") {
		t.Fatalf("metrics payload missing rpc requests with default identity (%d bytes)", len(got))
	}
}

func TestBootWithBrokenEndpointSurfacesError(t *testing.T) {
	telemetry, _, bootErr := otelobs.Boot(otelobs.Config{
		Endpoint:   "ftp://127.0.0.1:9",
		LicenseKey: "unit-test-license-key-16",
	})
	if bootErr == nil {
		telemetry.RecordRPC("/users.v1.AuthService/Login", observability.RPCStatusOK, time.Millisecond)
		bootErr = telemetry.Shutdown(context.Background())
	}
	if bootErr == nil {
		t.Fatal("Boot+Shutdown against ftp endpoint both succeeded, want an error somewhere")
	}
}
