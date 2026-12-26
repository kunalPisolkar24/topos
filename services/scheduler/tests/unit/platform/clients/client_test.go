package clients_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/clients"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability"
)

type serviceCase struct {
	name      string
	path      string
	procedure string
}

var services = []serviceCase{
	{name: "users", path: "/api/v1/sessions/cleanup", procedure: "cleanup"},
	{name: "content", path: "/api/v1/outbox/claim", procedure: "claim"},
}

func newClient(tc serviceCase, baseURL, apiKey string, telemetry observability.Telemetry) *clients.Client {
	return clients.New(tc.name, clients.Dependencies{BaseURL: baseURL, APIKey: apiKey, Telemetry: telemetry})
}

func TestPostSendsAPIKeyHeaderAndBody(t *testing.T) {
	for _, tc := range services {
		t.Run(tc.name, func(t *testing.T) {
			var seen map[string]any
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != tc.path {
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
				_, _ = io.WriteString(w, `{"ok":true}`)
			}))
			defer server.Close()

			client := newClient(tc, server.URL, "local-dev-api-key-16-chars", observability.NullTelemetry{})
			raw, err := client.Post(context.Background(), tc.path, map[string]any{"probe": 1})
			if err != nil {
				t.Fatal(err)
			}
			if string(raw) != `{"ok":true}` || seen["probe"] != float64(1) {
				t.Fatalf("unexpected exchange: %s / %v", raw, seen)
			}
		})
	}
}

func TestPostReportsNonSuccessWithoutSecrets(t *testing.T) {
	cases := []struct {
		serviceCase
		statusBody string
		wantCode   string
	}{
		{services[0], "denied", ""},
		{services[1], `{"code":"UNAUTHENTICATED","message":"authentication failed"}`, "UNAUTHENTICATED"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = io.WriteString(w, tc.statusBody)
			}))
			defer server.Close()

			client := newClient(tc.serviceCase, server.URL, "super-secret-key-value", observability.NullTelemetry{})
			_, err := client.Post(context.Background(), tc.path, struct{}{})
			if err == nil {
				t.Fatal("expected an error")
			}
			if !strings.HasPrefix(err.Error(), tc.name+":") || !strings.Contains(err.Error(), "401") ||
				(tc.wantCode != "" && !strings.Contains(err.Error(), tc.wantCode)) ||
				strings.Contains(err.Error(), "super-secret-key-value") {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestPostRejectsOversizedResponse(t *testing.T) {
	for _, tc := range services {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.WriteString(w, strings.Repeat("x", 1<<20+1))
			}))
			defer server.Close()

			client := newClient(tc, server.URL, "local-dev-api-key-16-chars", observability.NullTelemetry{})
			if _, err := client.Post(context.Background(), tc.path, struct{}{}); err == nil || !strings.Contains(err.Error(), "exceeds") {
				t.Fatalf("expected a size error: %v", err)
			}
		})
	}
}

func TestPostHonoursCancellation(t *testing.T) {
	for _, tc := range services {
		t.Run(tc.name, func(t *testing.T) {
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
			client := newClient(tc, server.URL, "local-dev-api-key-16-chars", observability.NullTelemetry{})
			if _, err := client.Post(ctx, tc.path, struct{}{}); err == nil {
				t.Fatal("expected a cancellation error")
			}
		})
	}
}

func TestPostReportsMalformedURL(t *testing.T) {
	for _, tc := range services {
		t.Run(tc.name, func(t *testing.T) {
			client := newClient(tc, "http://[::1", "local-dev-api-key-16-chars", observability.NullTelemetry{})
			if _, err := client.Post(context.Background(), tc.path, struct{}{}); err == nil {
				t.Fatal("expected a URL error")
			}
			if _, err := client.Post(context.Background(), "claim", struct{}{}); err == nil {
				t.Fatal("expected a URL error for a slashless path")
			}
		})
	}
}

func TestPostReportsMarshalFailure(t *testing.T) {
	for _, tc := range services {
		t.Run(tc.name, func(t *testing.T) {
			client := newClient(tc, "http://localhost:8090", "local-dev-api-key-16-chars", observability.NullTelemetry{})
			if _, err := client.Post(context.Background(), tc.path, make(chan int)); err == nil {
				t.Fatal("an unmarshalable body must fail")
			}
		})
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
	type step struct {
		status int
		body   string
		code   observability.DownstreamCode
		fails  bool
	}
	cases := []struct {
		serviceCase
		steps []step
	}{
		{services[0], []step{
			{http.StatusOK, `{"deleted":1}`, observability.DownstreamOK, false},
			{http.StatusServiceUnavailable, `{"code":"unavailable","message":"down"}`, observability.DownstreamUnavailable, true},
			{http.StatusUnauthorized, "denied", observability.DownstreamError, true},
		}},
		{services[1], []step{
			{http.StatusOK, `{"events":[]}`, observability.DownstreamOK, false},
			{http.StatusServiceUnavailable, `{"code":"UNAVAILABLE","message":"down"}`, observability.DownstreamCode("UNAVAILABLE"), true},
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				s := tc.steps[min(int(calls.Add(1)-1), len(tc.steps)-1)]
				if s.status != http.StatusOK {
					w.WriteHeader(s.status)
				}
				_, _ = io.WriteString(w, s.body)
			}))
			defer server.Close()

			recorder := &recordingTelemetry{}
			client := newClient(tc.serviceCase, server.URL, "local-dev-api-key-16-chars", recorder)
			ctx := context.Background()
			for _, s := range tc.steps {
				_, err := client.Post(ctx, tc.path, struct{}{})
				if s.fails && err == nil {
					t.Fatal("expected a downstream error")
				}
				if !s.fails && err != nil {
					t.Fatalf("Post: %v", err)
				}
			}

			if len(recorder.downstream) != len(tc.steps) {
				t.Fatalf("downstream = %+v, want %d calls", recorder.downstream, len(tc.steps))
			}
			for i, s := range tc.steps {
				want := downstreamCall{procedure: tc.procedure, code: s.code}
				if recorder.downstream[i] != want {
					t.Fatalf("downstream[%d] = %+v, want %+v", i, recorder.downstream[i], want)
				}
			}
		})
	}
}

func TestPostReportsReadFailure(t *testing.T) {
	for _, tc := range services {
		t.Run(tc.name, func(t *testing.T) {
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

			client := newClient(tc, server.URL, "local-dev-api-key-16-chars", observability.NullTelemetry{})
			if _, err := client.Post(context.Background(), tc.path, struct{}{}); err == nil {
				t.Fatal("a dropped response must fail")
			}
		})
	}
}
