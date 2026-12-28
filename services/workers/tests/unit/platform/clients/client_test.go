package clients_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/clients"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/observability"
)

func TestDoEncodeError(t *testing.T) {
	client := clients.New("test", clients.Dependencies{BaseURL: "http://localhost:1", APIKey: "k"})

	_, err := client.Do(context.Background(), clients.Request{
		Method:    http.MethodPost,
		Procedure: "test_encode",
		Path:      "/x",
		Body:      make(chan int),
	})
	if err == nil || !strings.Contains(err.Error(), "encode") {
		t.Fatalf("err = %v, want encode refusal", err)
	}
}

type errReader struct{}

func (errReader) Read(_ []byte) (int, error) { return 0, errors.New("read boom") }

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestDoReadError(t *testing.T) {
	httpClient := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Status:     "200 OK",
			Header:     make(http.Header),
			Body:       io.NopCloser(errReader{}),
			Request:    req,
		}, nil
	})}
	client := clients.New("test", clients.Dependencies{BaseURL: "http://localhost:1", APIKey: "k", HTTP: httpClient})

	_, err := client.Do(context.Background(), clients.Request{
		Method:    http.MethodGet,
		Procedure: "test_read",
		Path:      "/x",
	})
	if err == nil || !strings.Contains(err.Error(), "read") {
		t.Fatalf("err = %v, want read refusal", err)
	}
}

func TestDoRecordsTelemetry(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(srv.Close)
	client := clients.New("test", clients.Dependencies{
		BaseURL:   srv.URL,
		APIKey:    "k",
		Telemetry: observability.NullTelemetry{},
	})

	raw, err := client.Do(context.Background(), clients.Request{
		Method:    http.MethodGet,
		Procedure: "test_ok",
		Path:      "/x",
	})
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	if string(raw) != "{}" {
		t.Fatalf("raw = %s, want {}", raw)
	}
}
