package observability_test

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability"
)

const (
	inboundTraceID = "4bf92f3577b34da6a3ce929d0e0e4736"
	inboundSpanID  = "00f067aa0ba902b7"
)

func decodeLines(t *testing.T, out *bytes.Buffer) []map[string]any {
	t.Helper()
	var records []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		if line == "" {
			continue
		}
		var record map[string]any
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			t.Fatalf("log line is not JSON: %q: %v", line, err)
		}
		records = append(records, record)
	}
	return records
}

func TestNewLoggerEmitsJSONWithIdentityFields(t *testing.T) {
	var out bytes.Buffer
	logger := observability.NewLogger("info", "scheduler", "1.2.3", "prod", &out, nil)

	logger.Info("batch completed", zap.String("consumer", "payments"), zap.Error(context.DeadlineExceeded))
	logger.Debug("below the configured level")

	records := decodeLines(t, &out)
	if len(records) != 1 {
		t.Fatalf("records = %d, want exactly the info record (debug gated out)", len(records))
	}
	record := records[0]
	for key, want := range map[string]any{
		"level":       "info",
		"msg":         "batch completed",
		"service":     "scheduler",
		"version":     "1.2.3",
		"environment": "prod",
		"consumer":    "payments",
	} {
		if record[key] != want {
			t.Errorf("record[%q] = %v, want %v (record: %v)", key, record[key], want, record)
		}
	}
	if _, ok := record["time"]; !ok {
		t.Errorf("record has no time field: %v", record)
	}
}

func TestNewLoggerTeeReachesTheExtraCore(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)
	var out bytes.Buffer
	logger := observability.NewLogger("debug", "", "", "", &out, core)

	logger.Debug("both sinks")

	if got := logs.FilterMessage("both sinks").Len(); got != 1 {
		t.Errorf("extra core records = %d, want one", got)
	}
	records := decodeLines(t, &out)
	if len(records) != 1 {
		t.Fatalf("stdout records = %d, want one", len(records))
	}
	if _, present := records[0]["service"]; present {
		t.Errorf("blank identity must be omitted, got %v", records[0])
	}
}

func TestFromContextAddsTraceFieldsOnlyWithAValidSpan(t *testing.T) {
	var out bytes.Buffer
	logger := observability.NewLogger("info", "scheduler", "dev", "dev", &out, nil)

	traceID, err := trace.TraceIDFromHex(inboundTraceID)
	if err != nil {
		t.Fatal(err)
	}
	spanID, err := trace.SpanIDFromHex(inboundSpanID)
	if err != nil {
		t.Fatal(err)
	}
	sc := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID: traceID,
		SpanID:  spanID,
	})
	ctx := trace.ContextWithSpanContext(context.Background(), sc)
	observability.FromContext(ctx, logger).Info("traced")
	observability.FromContext(context.Background(), logger).Info("untraced")
	observability.FromContext(ctx, nil).Info("nowhere")

	records := decodeLines(t, &out)
	if len(records) != 2 {
		t.Fatalf("records = %d, want traced + untraced (nil base logs nowhere)", len(records))
	}
	if records[0]["trace_id"] != inboundTraceID || records[0]["span_id"] != inboundSpanID {
		t.Errorf("traced record ids = %v/%v, want the span's ids", records[0]["trace_id"], records[0]["span_id"])
	}
	if _, present := records[1]["trace_id"]; present {
		t.Errorf("untraced record carries trace fields: %v", records[1])
	}
}

func TestNewLoggerCheckHonoursEachCoresLevel(t *testing.T) {
	// Stdout core disabled at error, extra core enabled at debug: an info
	// record reaches only the extra core.
	extra, extraLogs := observer.New(zapcore.DebugLevel)
	var out bytes.Buffer
	observability.NewLogger("error", "", "", "", &out, extra).Info("extra only")

	if got := extraLogs.FilterMessage("extra only").Len(); got != 1 {
		t.Errorf("extra core records = %d, want one", got)
	}
	if records := decodeLines(t, &out); len(records) != 0 {
		t.Errorf("stdout records = %d, want none at the error level", len(records))
	}

	// Stdout core enabled at debug, extra core disabled at error: a debug
	// record reaches only stdout.
	extra, extraLogs = observer.New(zapcore.ErrorLevel)
	logger := observability.NewLogger("debug", "", "", "", &out, extra)
	logger.Debug("stdout only")

	if got := extraLogs.FilterMessage("stdout only").Len(); got != 0 {
		t.Errorf("extra core records = %d, want none at the error level", got)
	}
	records := decodeLines(t, &out)
	if len(records) != 1 || records[0]["msg"] != "stdout only" {
		t.Fatalf("stdout records = %v, want only the debug record", records)
	}
}

func TestNewLoggerFallsBackToInfoOnAnUnknownLevel(t *testing.T) {
	var out bytes.Buffer
	logger := observability.NewLogger("bogus", "", "", "", &out, nil)

	logger.Debug("suppressed at the info fallback")
	logger.Info("kept")

	if records := decodeLines(t, &out); len(records) != 1 || records[0]["msg"] != "kept" {
		t.Fatalf("records = %v, want only the info record", records)
	}
}
