package usersclient_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/usersclient"
)

func TestIngestEventPostsAndDecodes(t *testing.T) {
	var path, body string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		raw, _ := io.ReadAll(r.Body)
		body = string(raw)
		_, _ = w.Write([]byte(`{"inserted":false}`))
	}))
	defer server.Close()

	client := usersclient.New(usersclient.Dependencies{BaseURL: server.URL, APIKey: "local-dev-api-key-16-chars", Telemetry: observability.NullTelemetry{}})
	inserted, err := client.IngestEvent(context.Background(), usersclient.IngestRequest{
		EventID: "evt_1", Environment: "sandbox", EventType: "ping",
		OccurredAt: "2026-12-07T10:00:00Z", Payload: []byte(`{}`),
	})
	if err != nil || inserted {
		t.Fatalf("IngestEvent = (%v, %v), want duplicate (false, nil)", inserted, err)
	}
	if path != "/users.v1.PaymentWorkerService/IngestEvent" {
		t.Fatalf("path = %s", path)
	}
	if !strings.Contains(body, `"payload":"e30="`) {
		t.Fatalf("payload must encode as base64: %s", body)
	}
}

func TestPostTransportAndDecodeErrors(t *testing.T) {
	closed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := closed.URL
	closed.Close()
	client := usersclient.New(usersclient.Dependencies{BaseURL: url, APIKey: "local-dev-api-key-16-chars", Telemetry: observability.NullTelemetry{}})
	if _, err := client.IngestEvent(context.Background(), usersclient.IngestRequest{EventID: "e1"}); err == nil {
		t.Fatal("an unreachable users service must fail")
	}

	garbage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`not json`))
	}))
	defer garbage.Close()
	bad := usersclient.New(usersclient.Dependencies{BaseURL: garbage.URL, APIKey: "local-dev-api-key-16-chars", Telemetry: observability.NullTelemetry{}})
	if _, err := bad.IngestEvent(context.Background(), usersclient.IngestRequest{EventID: "e1"}); err == nil {
		t.Fatal("a non-JSON response must fail decoding")
	}

	oversized := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(make([]byte, (1<<20)+2))
	}))
	defer oversized.Close()
	big := usersclient.New(usersclient.Dependencies{BaseURL: oversized.URL, APIKey: "local-dev-api-key-16-chars", Telemetry: observability.NullTelemetry{}})
	if _, err := big.IngestEvent(context.Background(), usersclient.IngestRequest{EventID: "e1"}); err == nil {
		t.Fatal("an oversized response must fail")
	}
}

func TestPostRejectsMalformedBaseURL(t *testing.T) {
	client := usersclient.New(usersclient.Dependencies{BaseURL: "://bad", APIKey: "local-dev-api-key-16-chars", Telemetry: observability.NullTelemetry{}})
	if _, err := client.IngestEvent(context.Background(), usersclient.IngestRequest{EventID: "e1"}); err == nil {
		t.Fatal("a malformed base URL must fail the request build")
	}
}

func TestPostNonJSONErrorBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`oops`))
	}))
	defer server.Close()
	client := usersclient.New(usersclient.Dependencies{BaseURL: server.URL, APIKey: "local-dev-api-key-16-chars", Telemetry: observability.NullTelemetry{}})
	_, err := client.IngestEvent(context.Background(), usersclient.IngestRequest{EventID: "e1"})
	if err == nil {
		t.Fatal("a 502 with a plain body must fail")
	}
	if errors.Is(err, usersclient.ErrInvalidArgument) {
		t.Fatalf("error = %v, want a retryable error, not ErrInvalidArgument", err)
	}
}

func TestPostSurfacesErrorStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"code":"invalid_argument","message":"bad"}`))
	}))
	defer server.Close()

	client := usersclient.New(usersclient.Dependencies{BaseURL: server.URL, APIKey: "local-dev-api-key-16-chars", Telemetry: observability.NullTelemetry{}})
	_, err := client.IngestEvent(context.Background(), usersclient.IngestRequest{EventID: "e1"})
	if err == nil || !strings.Contains(err.Error(), "invalid_argument") {
		t.Fatalf("error = %v, want invalid_argument surfaced", err)
	}
	if !errors.Is(err, usersclient.ErrInvalidArgument) {
		t.Fatalf("error = %v, want ErrInvalidArgument", err)
	}
	var rpcErr *usersclient.Error
	if !errors.As(err, &rpcErr) || rpcErr.Code != "invalid_argument" || rpcErr.StatusCode != http.StatusBadRequest {
		t.Fatalf("error = %#v, want typed invalid_argument error", err)
	}
}
