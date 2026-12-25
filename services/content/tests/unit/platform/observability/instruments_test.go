package observability_test

import (
	"bytes"
	"compress/gzip"
	"context"
	otelobs "github.com/kunalPisolkar24/topos/services/content/internal/platform/observability/otel"
	"io"
	"testing"
	"time"

	metricv1 "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	tracev1 "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	commonv1 "go.opentelemetry.io/proto/otlp/common/v1"
	otlptrace "go.opentelemetry.io/proto/otlp/trace/v1"
	"google.golang.org/protobuf/proto"

	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
)

type metricPoint struct {
	attributes map[string]string
	value      int64
}

func metricPoints(t *testing.T, payloads [][]byte) map[string][]metricPoint {
	t.Helper()
	points := map[string][]metricPoint{}
	for _, raw := range decodeAll(t, payloads) {
		export := &metricv1.ExportMetricsServiceRequest{}
		if proto.Unmarshal(raw, export) != nil {
			continue
		}
		for _, resource := range export.ResourceMetrics {
			for _, scope := range resource.ScopeMetrics {
				for _, metric := range scope.Metrics {
					if sum := metric.GetSum(); sum != nil {
						for _, point := range sum.DataPoints {
							points[metric.Name] = append(points[metric.Name], metricPoint{
								attributes: attributesOf(point.Attributes),
								value:      point.GetAsInt(),
							})
						}
					}
				}
			}
		}
	}
	return points
}

func metricNames(t *testing.T, payloads [][]byte) map[string]bool {
	t.Helper()
	names := map[string]bool{}
	for _, raw := range decodeAll(t, payloads) {
		export := &metricv1.ExportMetricsServiceRequest{}
		if proto.Unmarshal(raw, export) != nil {
			continue
		}
		for _, resource := range export.ResourceMetrics {
			for _, scope := range resource.ScopeMetrics {
				for _, metric := range scope.Metrics {
					names[metric.Name] = true
				}
			}
		}
	}
	return names
}

type spanRecord struct {
	name       string
	attributes map[string]string
	statusCode otlptrace.Status_StatusCode
}

func exportedSpans(t *testing.T, payloads [][]byte) []spanRecord {
	t.Helper()
	var spans []spanRecord
	for _, raw := range decodeAll(t, payloads) {
		export := &tracev1.ExportTraceServiceRequest{}
		if proto.Unmarshal(raw, export) != nil {
			continue
		}
		for _, resource := range export.ResourceSpans {
			for _, scope := range resource.ScopeSpans {
				for _, span := range scope.Spans {
					spans = append(spans, spanRecord{
						name:       span.Name,
						attributes: attributesOf(span.Attributes),
						statusCode: span.Status.GetCode(),
					})
				}
			}
		}
	}
	return spans
}

func decodeAll(t *testing.T, payloads [][]byte) [][]byte {
	t.Helper()
	var decoded [][]byte
	for _, payload := range payloads {
		raw := payload
		if gunzip, err := gzip.NewReader(bytes.NewReader(raw)); err == nil {
			decompressed, err := io.ReadAll(gunzip)
			_ = gunzip.Close()
			if err != nil {
				t.Fatalf("unwrapping the gzipped payload: %v", err)
			}
			raw = decompressed
		}
		decoded = append(decoded, raw)
	}
	return decoded
}

func attributesOf(attributes []*commonv1.KeyValue) map[string]string {
	out := map[string]string{}
	for _, attribute := range attributes {
		out[attribute.Key] = stringOf(attribute.Value)
	}
	return out
}

func TestTheWiredServiceExportsTheFrozenInstruments(t *testing.T) {
	receiver := newOTLPReceiver(t)
	tel, _, err := otelobs.Boot(wiredConfig(receiver.endpoint, "prod"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tel.Shutdown(context.Background()) })

	tel.RecordRPC("Query.chat", observability.RPCStatusOK, 12*time.Millisecond)
	tel.RecordRPC("Mutation.deleteChat", observability.RPCStatus("not_found"), 4*time.Millisecond)
	tel.RecordRPC("/content.PostService/GetPost", observability.RPCStatusOK, time.Millisecond)
	tel.RecordRPC("plainprocedure", observability.RPCStatusOK, time.Millisecond)
	tel.RecordCacheOp(observability.CacheOperationChat, observability.CacheHit, time.Millisecond)
	tel.RecordDatastoreOp(observability.DatastoreOperationChat, observability.DatastoreNotFound, 3*time.Millisecond)
	tel.RecordRateLimitRefusal("create")
	tel.RecordAuthRefusal(observability.AuthRefusalAPIKey)
	tel.RecordDownstream(observability.DownstreamAI, "Summarize", "ok", time.Millisecond)

	drain, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := tel.Shutdown(drain); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}

	names := metricNames(t, receiver.payloads("/v1/metrics"))
	for _, want := range []string{
		otelobs.InstrumentRPCRequests,
		otelobs.InstrumentRPCErrors,
		otelobs.InstrumentRPCDuration,
		otelobs.InstrumentCacheOperations,
		otelobs.InstrumentCacheDuration,
		otelobs.InstrumentDatastoreOperations,
		otelobs.InstrumentDatastoreDuration,
		otelobs.InstrumentRateLimitRefusals,
		otelobs.InstrumentAuthRefusals,
		otelobs.InstrumentDownstreamRequests,
		otelobs.InstrumentDownstreamDuration,
	} {
		if !names[want] {
			t.Errorf("the export carries no %s; the metric inventory is a contract", want)
		}
	}

	points := metricPoints(t, receiver.payloads("/v1/metrics"))
	assertPoint(t, points, otelobs.InstrumentRPCRequests,
		map[string]string{"procedure": "Query.chat", "code": "ok"}, 1)
	assertPoint(t, points, otelobs.InstrumentRPCRequests,
		map[string]string{"procedure": "Mutation.deleteChat", "code": "not_found"}, 1)
	assertPoint(t, points, otelobs.InstrumentRPCErrors,
		map[string]string{"procedure": "Mutation.deleteChat", "code": "not_found"}, 1)
	assertPoint(t, points, otelobs.InstrumentCacheOperations,
		map[string]string{"operation": "chat", "result": "hit"}, 1)
	assertPoint(t, points, otelobs.InstrumentDatastoreOperations,
		map[string]string{"operation": "chat", "result": "not_found"}, 1)
	assertPoint(t, points, otelobs.InstrumentRateLimitRefusals,
		map[string]string{"scope": "create"}, 1)
	assertPoint(t, points, otelobs.InstrumentAuthRefusals,
		map[string]string{"reason": "api_key"}, 1)
	assertPoint(t, points, otelobs.InstrumentDownstreamRequests,
		map[string]string{"service": "ai", "procedure": "Summarize", "code": "ok"}, 1)
}

func TestTheProcedureSpanCarriesTheRPCConventions(t *testing.T) {
	receiver := newOTLPReceiver(t)
	tel, _, err := otelobs.Boot(wiredConfig(receiver.endpoint, "prod"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tel.Shutdown(context.Background()) })

	_, end := tel.TrackRPC(context.Background(), "Query.chat")
	end(observability.RPCStatusOK)
	_, failed := tel.TrackRPC(context.Background(), "Mutation.deleteChat")
	failed(observability.RPCStatus("not_found"))
	_, slashEnd := tel.TrackRPC(context.Background(), "/content.PostService/GetPost")
	slashEnd(observability.RPCStatusOK)
	_, plainEnd := tel.TrackRPC(context.Background(), "HealthCheck")
	plainEnd(observability.RPCStatusOK)
	_, restEnd := tel.TrackRPC(context.Background(), "REST./api/v1/health")
	restEnd(observability.RPCStatusOK)

	drain, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := tel.Shutdown(drain); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}

	spans := exportedSpans(t, receiver.payloads("/v1/traces"))
	var served, failedSpan, slashSpan, plainSpan, restSpan *spanRecord
	for index := range spans {
		switch spans[index].name {
		case "Query.chat":
			served = &spans[index]
		case "Mutation.deleteChat":
			failedSpan = &spans[index]
		case "content.PostService/GetPost":
			slashSpan = &spans[index]
		case "HealthCheck":
			plainSpan = &spans[index]
		case "REST./api/v1/health":
			restSpan = &spans[index]
		}
	}
	if slashSpan == nil {
		t.Fatal("the export carries no slash-shaped span")
	}
	if slashSpan.attributes["rpc.service"] != "content.PostService" || slashSpan.attributes["rpc.method"] != "GetPost" {
		t.Errorf("slash span conventions = (%q, %q), want (content.PostService, GetPost)",
			slashSpan.attributes["rpc.service"], slashSpan.attributes["rpc.method"])
	}
	if plainSpan == nil {
		t.Fatal("the export carries no plain-procedure span")
	}
	if plainSpan.attributes["rpc.service"] != "" {
		t.Errorf("plain span rpc.service = %q, want empty", plainSpan.attributes["rpc.service"])
	}
	if restSpan == nil {
		t.Fatal("the export carries no REST span")
	}
	if restSpan.attributes["rpc.system"] != "rest" {
		t.Errorf("REST span rpc.system = %q, want rest", restSpan.attributes["rpc.system"])
	}
	if served == nil {
		t.Fatal("the export carries no GetChat span")
	}
	for key, want := range map[string]string{
		"rpc.system":  "graphql",
		"rpc.service": "Query",
		"rpc.method":  "Query.chat",
	} {
		if served.attributes[key] != want {
			t.Errorf("span %s = %q, want %q", key, served.attributes[key], want)
		}
	}
	if failedSpan == nil {
		t.Fatal("the export carries no DeleteChat span")
	}
	if failedSpan.attributes["rpc.error_code"] != "not_found" {
		t.Errorf("the failed span carries error code %q, want not_found",
			failedSpan.attributes["rpc.error_code"])
	}
	if failedSpan.statusCode != otlptrace.Status_STATUS_CODE_ERROR {
		t.Errorf("the failed span status = %v, want ERROR", failedSpan.statusCode)
	}
}

func assertPoint(t *testing.T, points map[string][]metricPoint, name string, attributes map[string]string, value int64) {
	t.Helper()
	for _, point := range points[name] {
		match := true
		for key, want := range attributes {
			if point.attributes[key] != want {
				match = false
				break
			}
		}
		if match && point.value == value {
			return
		}
	}
	t.Errorf("%s carries no point with %v at %d; the exported points are %v", name, attributes, value, points[name])
}
