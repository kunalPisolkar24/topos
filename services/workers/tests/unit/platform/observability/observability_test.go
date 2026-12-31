package observability_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/hex"
	otelobs "github.com/kunalPisolkar24/topos/services/workers/internal/platform/observability/otel"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	logsv1 "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	tracev1 "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	commonv1 "go.opentelemetry.io/proto/otlp/common/v1"
	"go.uber.org/zap"
	"google.golang.org/protobuf/proto"

	"github.com/kunalPisolkar24/topos/services/workers/internal/config"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/observability"
)

type otlpReceiver struct {
	endpoint string
	mu       sync.Mutex
	hits     map[string]int
	bodies   map[string][][]byte
}

func newOTLPReceiver(t *testing.T) *otlpReceiver {
	t.Helper()
	receiver := &otlpReceiver{hits: map[string]int{}, bodies: map[string][][]byte{}}
	mux := http.NewServeMux()
	for _, path := range []string{"/v1/traces", "/v1/metrics", "/v1/logs"} {
		mux.HandleFunc(path, receiver.collect)
	}
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	receiver.endpoint = server.URL
	return receiver
}

func (r *otlpReceiver) collect(w http.ResponseWriter, req *http.Request) {
	body, err := io.ReadAll(req.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	r.mu.Lock()
	r.hits[req.URL.Path]++
	r.bodies[req.URL.Path] = append(r.bodies[req.URL.Path], body)
	r.mu.Unlock()
	w.WriteHeader(http.StatusOK)
}

type source map[string]string

func (s source) Get(key string) (string, bool) {
	value, ok := s[key]
	return value, ok
}

func resolvePlane(extra map[string]string) config.Config {
	values := source{
		"CONTENT_BASE_URL": "http://localhost:8091",
		"CONTENT_API_KEY":  "content-api-key-0123456789",
		"AI_BASE_URL":      "http://localhost:8000",
		"AI_API_KEY":       "ai-api-key-0123456789abcde",
		"KAFKA_BROKERS":    "localhost:9092",
	}
	for key, value := range extra {
		values[key] = value
	}
	cfg, err := config.Resolve(values)
	if err != nil {
		panic(err)
	}
	return cfg
}

func otelConfig(cfg config.Config) otelobs.Config {
	return otelobs.Config{
		Endpoint:       cfg.OTelEndpoint,
		LicenseKey:     cfg.NewRelicKey,
		ServiceName:    cfg.OTelName,
		ServiceVersion: cfg.OTelVersion,
		SampleRatio:    cfg.OTelSampleRatio,
		Level:          cfg.LogLevel,
	}
}

func TestNullBootLeavesTheEngineUntouched(t *testing.T) {
	tel, logger, err := otelobs.Boot(otelConfig(resolvePlane(nil)), "dev")
	if err != nil {
		t.Fatal(err)
	}
	if logger == nil {
		t.Fatal("the null boot must return a logger")
	}
	if _, ok := tel.(observability.NullTelemetry); !ok {
		t.Fatalf("Boot = %T, want NullTelemetry", tel)
	}
	engine := gin.New()
	before := len(engine.Handlers)
	observability.Wire(tel, engine)
	if len(engine.Handlers) != before {
		t.Fatal("the null boot must not install middleware")
	}
	ctx, end := tel.TrackJob(context.Background(), "session-cleanup")
	if ctx == nil || end == nil {
		t.Fatal("TrackJob returned nils")
	}
	end()
	tel.RecordJob("session-cleanup", observability.JobSuccess, time.Millisecond)
	tel.RecordFailure("session-cleanup", "api_call")
	tel.RecordDownstream("IngestEvent", observability.DownstreamOK, time.Millisecond)
	if err := tel.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := tel.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestWiredBootPushesAllSignals(t *testing.T) {
	receiver := newOTLPReceiver(t)
	cfg := resolvePlane(map[string]string{
		"OTEL_EXPORTER_OTLP_ENDPOINT": receiver.endpoint,
		"NEW_RELIC_LICENSE_KEY":       "unit-test-license-key-16",
		"OTEL_SERVICE_NAME":           "workers-test",
		"OTEL_SERVICE_VERSION":        "1.2.3",
		"OTEL_TRACE_SAMPLE_RATIO":     "1",
	})
	tel, logger, err := otelobs.Boot(otelConfig(cfg), "prod")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tel.Shutdown(context.Background()) })
	if _, ok := tel.(*otelobs.TelemetryService); !ok {
		t.Fatalf("Boot = %T, want the wired service", tel)
	}

	engine := gin.New()
	before := len(engine.Handlers)
	observability.Wire(tel, engine)
	if len(engine.Handlers) <= before {
		t.Fatal("the wired boot must install otelgin middleware")
	}
	engine.GET("/check", func(c *gin.Context) { c.Status(http.StatusOK) })
	res := httptest.NewRecorder()
	engine.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/check", nil))
	if res.Code != http.StatusOK {
		t.Fatalf("route status = %d", res.Code)
	}

	ctx, end := tel.TrackJob(context.Background(), "payment-sweep")
	if ctx == nil || end == nil {
		t.Fatal("TrackJob returned nils")
	}
	end()
	tel.RecordJob("payment-sweep", observability.JobError, 12*time.Millisecond)
	tel.RecordFailure("payment-sweep", "api_call")
	tel.RecordDownstream("IngestEvent", observability.DownstreamOK, time.Millisecond)
	logger.Info("the tee must carry this record to OTLP and stdout")
	logger.With(zap.String("job", "payment-sweep")).Info("structured record")

	drain, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := tel.Flush(drain); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	for _, path := range []string{"/v1/traces", "/v1/metrics", "/v1/logs"} {
		if receiver.hits[path] == 0 {
			t.Errorf("the receiver never saw %s", path)
		}
	}
	attrs := resourceAttributes(t, receiver.bodies["/v1/traces"])
	for key, want := range map[string]string{
		"service.name":                "workers-test",
		"service.version":             "1.2.3",
		"deployment.environment":      "prod",
		"deployment.environment.name": "prod",
	} {
		if attrs[key] != want {
			t.Errorf("resource %s = %q, want %q", key, attrs[key], want)
		}
	}
}

func TestWiredBootFallsBackToDefaults(t *testing.T) {
	receiver := newOTLPReceiver(t)
	cfg := resolvePlane(map[string]string{
		"OTEL_EXPORTER_OTLP_ENDPOINT": receiver.endpoint,
		"NEW_RELIC_LICENSE_KEY":       "unit-test-license-key-16",
	})
	tel, _, err := otelobs.Boot(otelConfig(cfg), "dev")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tel.Shutdown(context.Background()) })
	_, end := tel.TrackJob(context.Background(), "payment-batch")
	end()
	drain, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := tel.Shutdown(drain); err != nil {
		t.Fatal(err)
	}
	attrs := resourceAttributes(t, receiver.bodies["/v1/traces"])
	if attrs["service.name"] != "workers" || attrs["service.version"] != "dev" ||
		attrs["deployment.environment"] != "dev" {
		t.Fatalf("unexpected fallback attributes: %v", attrs)
	}
}

func TestWiredBootJoinsInboundTraceAndLogCarriesIt(t *testing.T) {
	receiver := newOTLPReceiver(t)
	cfg := resolvePlane(map[string]string{
		"OTEL_EXPORTER_OTLP_ENDPOINT": receiver.endpoint,
		"NEW_RELIC_LICENSE_KEY":       "unit-test-license-key-16",
	})
	tel, logger, err := otelobs.Boot(otelConfig(cfg), "prod")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tel.Shutdown(context.Background()) })

	engine := gin.New()
	observability.Wire(tel, engine)
	engine.GET("/check", func(c *gin.Context) {
		observability.FromContext(c.Request.Context(), logger).Info("the record must carry the request trace")
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/check", nil)
	req.Header.Set("traceparent", "00-"+inboundTraceID+"-"+inboundSpanID+"-01")
	engine.ServeHTTP(httptest.NewRecorder(), req)

	drain, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := tel.Flush(drain); err != nil {
		t.Fatalf("Flush: %v", err)
	}

	if ids := spanTraceIDs(t, receiver.payloads("/v1/traces")); !containsID(ids, inboundTraceID) {
		t.Errorf("no span joined the inbound trace %s; exported ids were %v", inboundTraceID, ids)
	}
	if ids := logTraceIDs(t, receiver.payloads("/v1/logs")); !containsID(ids, inboundTraceID) {
		t.Errorf("no log record carried the request trace %s; exported ids were %v", inboundTraceID, ids)
	}
}

func (r *otlpReceiver) payloads(path string) [][]byte {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([][]byte(nil), r.bodies[path]...)
}

func unwrapGzip(t *testing.T, payload []byte) []byte {
	t.Helper()
	gunzip, err := gzip.NewReader(bytes.NewReader(payload))
	if err != nil {
		return payload
	}
	defer func() { _ = gunzip.Close() }()
	plain, err := io.ReadAll(gunzip)
	if err != nil {
		t.Fatalf("unwrapping the gzipped payload: %v", err)
	}
	return plain
}

func spanTraceIDs(t *testing.T, payloads [][]byte) []string {
	t.Helper()
	var ids []string
	for _, payload := range payloads {
		export := &tracev1.ExportTraceServiceRequest{}
		if proto.Unmarshal(unwrapGzip(t, payload), export) != nil {
			continue
		}
		for _, resourceSpans := range export.ResourceSpans {
			for _, scopeSpans := range resourceSpans.ScopeSpans {
				for _, span := range scopeSpans.Spans {
					ids = append(ids, hex.EncodeToString(span.TraceId))
				}
			}
		}
	}
	return ids
}

func logTraceIDs(t *testing.T, payloads [][]byte) []string {
	t.Helper()
	var ids []string
	for _, payload := range payloads {
		export := &logsv1.ExportLogsServiceRequest{}
		if proto.Unmarshal(unwrapGzip(t, payload), export) != nil {
			continue
		}
		for _, resourceLogs := range export.ResourceLogs {
			for _, scopeLogs := range resourceLogs.ScopeLogs {
				for _, record := range scopeLogs.LogRecords {
					ids = append(ids, hex.EncodeToString(record.TraceId))
				}
			}
		}
	}
	return ids
}

func containsID(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func resourceAttributes(t *testing.T, payloads [][]byte) map[string]string {
	t.Helper()
	for _, payload := range payloads {
		raw := payload
		if gunzip, err := gzip.NewReader(bytes.NewReader(raw)); err == nil {
			decompressed, err := io.ReadAll(gunzip)
			_ = gunzip.Close()
			if err == nil {
				raw = decompressed
			}
		}
		export := &tracev1.ExportTraceServiceRequest{}
		if proto.Unmarshal(raw, export) != nil {
			continue
		}
		for _, spans := range export.ResourceSpans {
			if spans.Resource == nil {
				continue
			}
			attrs := map[string]string{}
			for _, attr := range spans.Resource.Attributes {
				if typed, ok := attr.Value.Value.(*commonv1.AnyValue_StringValue); ok {
					attrs[attr.Key] = typed.StringValue
				}
			}
			return attrs
		}
	}
	t.Fatal("no decodable resource payload")
	return nil
}
