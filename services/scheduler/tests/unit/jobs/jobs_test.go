package jobs_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/usersclient"
)

func params() jobs.Parameters {
	return jobs.Parameters{
		SessionCleanupBatchLimit: 1000,
	}
}

func TestRegistry(t *testing.T) {
	registry := jobs.NewRegistry()
	names := registry.Names()
	if len(names) != 1 || names[0] != jobs.SessionCleanupName {
		t.Fatalf("unexpected registry: %v", names)
	}
	for _, name := range names {
		job, ok := registry.Lookup(name)
		if !ok || job.Name() != name {
			t.Fatalf("lookup failed for %q", name)
		}
	}
	if _, ok := registry.Lookup("unknown"); ok {
		t.Fatal("unknown job must not resolve")
	}
}

func TestJobsPostExpectedRequests(t *testing.T) {
	cases := []struct {
		name     string
		job      jobs.Job
		path     string
		response string
		verify   func(*testing.T, map[string]any)
		result   func(*testing.T, jobs.Result)
	}{
		{
			name:     jobs.SessionCleanupName,
			job:      jobs.SessionCleanup{},
			path:     "/api/v1/sessions/cleanup",
			response: `{"deleted":7}`,
			verify: func(t *testing.T, body map[string]any) {
				if body["batch_limit"] != float64(1000) || len(body) != 1 {
					t.Fatalf("unexpected body: %v", body)
				}
			},
			result: func(t *testing.T, result jobs.Result) {
				if result.Deleted != 7 {
					t.Fatalf("unexpected result: %+v", result)
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var body map[string]any
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != tc.path {
					t.Errorf("path: got %q, want %q", r.URL.Path, tc.path)
				}
				raw, err := io.ReadAll(r.Body)
				if err != nil {
					t.Error(err)
				}
				if err := json.Unmarshal(raw, &body); err != nil {
					t.Error(err)
				}
				_, _ = io.WriteString(w, tc.response)
			}))
			defer server.Close()

			client := usersclient.New(usersclient.Dependencies{BaseURL: server.URL, APIKey: "local-dev-api-key-16-chars", Telemetry: observability.NullTelemetry{}})
			result, err := tc.job.Run(context.Background(), client, params())
			if err != nil {
				t.Fatal(err)
			}
			tc.verify(t, body)
			tc.result(t, result)
		})
	}
}

func TestJobsPropagateFailures(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()
	client := usersclient.New(usersclient.Dependencies{BaseURL: server.URL, APIKey: "local-dev-api-key-16-chars", Telemetry: observability.NullTelemetry{}})

	job := jobs.SessionCleanup{}
	if _, err := job.Run(context.Background(), client, params()); err == nil {
		t.Fatalf("%s must propagate a non-2xx response", job.Name())
	}
}

func TestJobsRejectMalformedResponses(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "not-json")
	}))
	defer server.Close()
	client := usersclient.New(usersclient.Dependencies{BaseURL: server.URL, APIKey: "local-dev-api-key-16-chars", Telemetry: observability.NullTelemetry{}})

	job := jobs.SessionCleanup{}
	if _, err := job.Run(context.Background(), client, params()); err == nil {
		t.Fatalf("%s must reject a malformed response", job.Name())
	}
}
