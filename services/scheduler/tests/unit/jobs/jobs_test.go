package jobs_test

import (
	"context"
	"encoding/json"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/usersclient"
)

func params() jobs.Parameters {
	return jobs.Parameters{
		SweepEnvironment:          "sandbox",
		SessionCleanupBatchLimit:  1000,
		PaymentSweepBatchLimit:    2000,
		PaymentEventsCleanupLimit: 3000,
		PaymentEventsOlderThan:    168 * time.Hour,
		PaymentBatchLimit:         100,
		PaymentBatchLease:         120 * time.Second,
	}
}

func TestRegistry(t *testing.T) {
	registry := jobs.NewRegistry()
	names := registry.Names()
	if len(names) != 4 || names[0] != jobs.PaymentEventsCleanupName || names[1] != jobs.PaymentBatchName {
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
			path:     "/users.v1.UserService/Cleanup",
			response: `{"deleted":7}`,
			verify: func(t *testing.T, body map[string]any) {
				if body["batchLimit"] != float64(1000) || len(body) != 1 {
					t.Fatalf("unexpected body: %v", body)
				}
			},
			result: func(t *testing.T, result jobs.Result) {
				if result.Deleted != 7 || result.Canceled != 0 {
					t.Fatalf("unexpected result: %+v", result)
				}
			},
		},
		{
			name:     jobs.PaymentSweepName,
			job:      jobs.PaymentSweep{},
			path:     "/users.v1.PaymentWorkerService/Sweep",
			response: `{"canceled":5}`,
			verify: func(t *testing.T, body map[string]any) {
				if body["environment"] != "sandbox" || body["batchLimit"] != float64(2000) || len(body) != 3 {
					t.Fatalf("unexpected body: %v", body)
				}
				stamp, ok := body["sweepTime"].(string)
				if !ok {
					t.Fatalf("sweepTime is not a string: %v", body["sweepTime"])
				}
				if _, err := time.Parse(time.RFC3339Nano, stamp); err != nil {
					t.Fatalf("sweepTime is not RFC3339: %v", err)
				}
			},
			result: func(t *testing.T, result jobs.Result) {
				if result.Canceled != 5 || result.Deleted != 0 {
					t.Fatalf("unexpected result: %+v", result)
				}
			},
		},
		{
			name:     jobs.PaymentEventsCleanupName,
			job:      jobs.PaymentEventsCleanup{},
			path:     "/users.v1.PaymentWorkerService/Cleanup",
			response: `{"deleted":11}`,
			verify: func(t *testing.T, body map[string]any) {
				if body["olderThan"] != "604800s" || body["batchLimit"] != float64(3000) || len(body) != 2 {
					t.Fatalf("unexpected body: %v", body)
				}
			},
			result: func(t *testing.T, result jobs.Result) {
				if result.Deleted != 11 {
					t.Fatalf("unexpected result: %+v", result)
				}
			},
		},
		{
			name:     jobs.PaymentBatchName,
			job:      jobs.PaymentBatch{},
			path:     "/users.v1.PaymentWorkerService/ProcessBatch",
			response: `{"applied":1,"stale":2,"ignored":3,"retried":4,"orphaned":5}`,
			verify: func(t *testing.T, body map[string]any) {
				if body["batchLimit"] != float64(100) || body["lease"] != "120s" || len(body) != 2 {
					t.Fatalf("unexpected body: %v", body)
				}
			},
			result: func(t *testing.T, result jobs.Result) {
				if result.Applied != 1 || result.Stale != 2 || result.Ignored != 3 || result.Retried != 4 || result.Orphaned != 5 {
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

	all := []jobs.Job{jobs.SessionCleanup{}, jobs.PaymentSweep{}, jobs.PaymentEventsCleanup{}, jobs.PaymentBatch{}}
	for _, job := range all {
		if _, err := job.Run(context.Background(), client, params()); err == nil {
			t.Fatalf("%s must propagate a non-2xx response", job.Name())
		}
	}
}

func TestJobsRejectMalformedResponses(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "not-json")
	}))
	defer server.Close()
	client := usersclient.New(usersclient.Dependencies{BaseURL: server.URL, APIKey: "local-dev-api-key-16-chars", Telemetry: observability.NullTelemetry{}})

	all := []jobs.Job{jobs.SessionCleanup{}, jobs.PaymentSweep{}, jobs.PaymentEventsCleanup{}, jobs.PaymentBatch{}}
	for _, job := range all {
		if _, err := job.Run(context.Background(), client, params()); err == nil {
			t.Fatalf("%s must reject a malformed response", job.Name())
		}
	}
}

func TestFractionalDurationRendering(t *testing.T) {
	p := params()
	p.PaymentEventsOlderThan = 1500 * time.Millisecond
	var seen []any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Error(err)
		}
		seen = append(seen, body["olderThan"])
		_, _ = io.WriteString(w, `{"deleted":0}`)
	}))
	defer server.Close()

	client := usersclient.New(usersclient.Dependencies{BaseURL: server.URL, APIKey: "local-dev-api-key-16-chars", Telemetry: observability.NullTelemetry{}})
	if _, err := (jobs.PaymentEventsCleanup{}).Run(context.Background(), client, p); err != nil {
		t.Fatal(err)
	}
	p.PaymentEventsOlderThan = 0
	if _, err := (jobs.PaymentEventsCleanup{}).Run(context.Background(), client, p); err != nil {
		t.Fatal(err)
	}
	if len(seen) != 2 || seen[0] != "1.5s" || seen[1] != "0s" {
		t.Fatalf("unexpected durations: %v", seen)
	}
}
