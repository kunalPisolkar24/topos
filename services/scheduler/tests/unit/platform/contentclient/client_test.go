package contentclient_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/contentclient"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability"
)

func TestPostSendsAPIKeyHeaderAndBody(t *testing.T) {
	var seen map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/outbox/claim" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("x-api-key"); got != "local-dev-api-key-16-chars" {
			t.Errorf("unexpected API key header: %q", got)
		}
		if got := r.Header.Get("Connect-Protocol-Version"); got != "" {
			t.Errorf("unexpected protocol header: %q", got)
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("unexpected content type: %q", got)
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		if err := json.Unmarshal(body, &seen); err != nil {
			t.Error(err)
		}
		_, _ = io.WriteString(w, `{"events":[]}`)
	}))
	defer server.Close()

	client := contentclient.New(contentclient.Dependencies{BaseURL: server.URL, APIKey: "local-dev-api-key-16-chars", Telemetry: observability.NullTelemetry{}})
	raw, err := client.Post(context.Background(), "/api/v1/outbox/claim", map[string]any{"claimed_by": "scheduler", "lease_seconds": 30, "limit": 100})
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `{"events":[]}` || seen["claimed_by"] != "scheduler" || seen["lease_seconds"] != float64(30) || seen["limit"] != float64(100) {
		t.Fatalf("unexpected exchange: %s / %v", raw, seen)
	}
}

func TestPostRejectsOversizedResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, strings.Repeat("x", 1<<20+1))
	}))
	defer server.Close()

	client := contentclient.New(contentclient.Dependencies{BaseURL: server.URL, APIKey: "local-dev-api-key-16-chars", Telemetry: observability.NullTelemetry{}})
	if _, err := client.Post(context.Background(), "/api/v1/outbox/claim", struct{}{}); err == nil || !strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("expected a size error: %v", err)
	}
}

func TestPostHonoursCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(2 * time.Second):
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	client := contentclient.New(contentclient.Dependencies{BaseURL: server.URL, APIKey: "local-dev-api-key-16-chars", Telemetry: observability.NullTelemetry{}})
	if _, err := client.Post(ctx, "/api/v1/outbox/claim", struct{}{}); err == nil {
		t.Fatal("expected a cancellation error")
	}
}

func TestPostReportsMalformedURL(t *testing.T) {
	client := contentclient.New(contentclient.Dependencies{BaseURL: "http://[::1", APIKey: "local-dev-api-key-16-chars", Telemetry: observability.NullTelemetry{}})
	if _, err := client.Post(context.Background(), "/api/v1/outbox/claim", struct{}{}); err == nil {
		t.Fatal("expected a URL error")
	}
	if _, err := client.Post(context.Background(), "claim", struct{}{}); err == nil {
		t.Fatal("expected a URL error for a slashless path")
	}
}

func TestPostReportsMarshalFailure(t *testing.T) {
	client := contentclient.New(contentclient.Dependencies{BaseURL: "http://localhost:8091", APIKey: "local-dev-api-key-16-chars", Telemetry: observability.NullTelemetry{}})
	if _, err := client.Post(context.Background(), "/api/v1/outbox/claim", make(chan int)); err == nil {
		t.Fatal("an unmarshalable body must fail")
	}
}

func TestPostReportsReadFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hijacker, ok := w.(http.Hijacker)
		if !ok {
			t.Error("the test server must support hijacking")
			return
		}
		conn, _, err := hijacker.Hijack()
		if err != nil {
			t.Error(err)
			return
		}
		_ = conn.Close()
	}))
	defer server.Close()

	client := contentclient.New(contentclient.Dependencies{BaseURL: server.URL, APIKey: "local-dev-api-key-16-chars", Telemetry: observability.NullTelemetry{}})
	if _, err := client.Post(context.Background(), "/api/v1/outbox/claim", struct{}{}); err == nil {
		t.Fatal("a dropped response must fail")
	}
}

func TestPostReportsNonSuccessWithoutSecrets(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, `{"code":"UNAUTHENTICATED","message":"authentication failed"}`)
	}))
	defer server.Close()

	client := contentclient.New(contentclient.Dependencies{BaseURL: server.URL, APIKey: "super-secret-key-value", Telemetry: observability.NullTelemetry{}})
	_, err := client.Post(context.Background(), "/api/v1/outbox/claim", struct{}{})
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "401") || !strings.Contains(err.Error(), "UNAUTHENTICATED") || strings.Contains(err.Error(), "super-secret-key-value") {
		t.Fatalf("unexpected error: %v", err)
	}
}

type downstreamCall struct {
	procedure string
	code      observability.DownstreamCode
}

type recordingTelemetry struct {
	observability.NullTelemetry
	downstream []downstreamCall
}

func (r *recordingTelemetry) RecordDownstream(procedure string, code observability.DownstreamCode, _ time.Duration) {
	r.downstream = append(r.downstream, downstreamCall{procedure: procedure, code: code})
}

func TestPostRecordsDownstream(t *testing.T) {
	var calls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		switch calls {
		case 1:
			_, _ = io.WriteString(w, `{"events":[]}`)
		default:
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = io.WriteString(w, `{"code":"UNAVAILABLE","message":"down"}`)
		}
	}))
	defer server.Close()

	recorder := &recordingTelemetry{}
	client := contentclient.New(contentclient.Dependencies{BaseURL: server.URL, APIKey: "local-dev-api-key-16-chars", Telemetry: recorder})
	ctx := context.Background()

	if _, err := client.Post(ctx, "/api/v1/outbox/claim", struct{}{}); err != nil {
		t.Fatalf("claim: %v", err)
	}
	if _, err := client.Post(ctx, "/api/v1/outbox/claim", struct{}{}); err == nil {
		t.Fatal("expected unavailable error")
	}

	want := []downstreamCall{
		{procedure: "claim", code: observability.DownstreamOK},
		{procedure: "claim", code: observability.DownstreamCode("UNAVAILABLE")},
	}
	if len(recorder.downstream) != len(want) {
		t.Fatalf("downstream = %+v, want %+v", recorder.downstream, want)
	}
	for i := range want {
		if recorder.downstream[i] != want[i] {
			t.Fatalf("downstream[%d] = %+v, want %+v", i, recorder.downstream[i], want[i])
		}
	}
}
