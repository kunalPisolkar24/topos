package jobs_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/contracts"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/clients/ai"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/clients/content"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/clients/users"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability"
)

func params() jobs.Parameters {
	return jobs.Parameters{
		SessionCleanupBatchLimit:        1000,
		OutboxBatchLimit:                100,
		OutboxClaimLease:                2 * time.Minute,
		PostIndexCleanupBatchLimit:      1000,
		PostIndexCleanupRetentionDays:   30,
		InteractionCleanupBatchLimit:    1000,
		InteractionCleanupRetentionDays: 30,
	}
}

type fakePublisher struct {
	attempts []jobs.Message
	failAt   int
	err      error
}

func (f *fakePublisher) Publish(_ context.Context, msg jobs.Message) error {
	f.attempts = append(f.attempts, msg)
	if f.failAt > 0 && len(f.attempts) == f.failAt {
		return f.err
	}
	return nil
}

var _ contracts.Publisher = (*fakePublisher)(nil)

type recordedCall struct {
	Path string
	Body map[string]any
}

type outboxServer struct {
	mu              sync.Mutex
	eventsJSON      string
	batches         []string
	publishedStatus int
	failedStatus    int
	calls           []recordedCall
}

func (s *outboxServer) handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		s.mu.Lock()
		s.calls = append(s.calls, recordedCall{Path: r.URL.Path, Body: body})
		eventsJSON := s.eventsJSON
		if r.URL.Path == "/api/v1/outbox/claim" && len(s.batches) > 0 {
			eventsJSON = s.batches[0]
			s.batches = s.batches[1:]
		}
		s.mu.Unlock()

		switch {
		case r.URL.Path == "/api/v1/outbox/claim":
			_, _ = io.WriteString(w, eventsJSON)
		case strings.HasSuffix(r.URL.Path, "/mark-published"):
			if s.publishedStatus != 0 {
				w.WriteHeader(s.publishedStatus)
				return
			}
			_, _ = io.WriteString(w, `{"status":"PUBLISHED"}`)
		case strings.HasSuffix(r.URL.Path, "/mark-failed"):
			if s.failedStatus != 0 {
				w.WriteHeader(s.failedStatus)
				return
			}
			_, _ = io.WriteString(w, `{"status":"failed_recorded"}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})
}

func (s *outboxServer) callsWith(suffix string) []recordedCall {
	s.mu.Lock()
	defer s.mu.Unlock()
	var matched []recordedCall
	for _, call := range s.calls {
		if strings.HasSuffix(call.Path, suffix) {
			matched = append(matched, call)
		}
	}
	return matched
}

func clientsFor(url string, pub jobs.Publisher) jobs.Clients {
	return jobs.Clients{
		Users: users.New(users.Dependencies{
			BaseURL: url, APIKey: "local-dev-api-key-16-chars", Telemetry: observability.NullTelemetry{},
		}),
		Content: content.New(content.Dependencies{
			BaseURL: url, APIKey: "local-dev-api-key-16-chars", Telemetry: observability.NullTelemetry{},
		}),
		AI: ai.New(ai.Dependencies{
			BaseURL: url, APIKey: "local-dev-api-key-16-chars", Telemetry: observability.NullTelemetry{},
		}),
		Publisher: pub,
	}
}

const sampleBatch = `{"events":[` +
	`{"id":"evt-1","type":"post.created","topic":"posts","key":"post-1","aggregate_id":"post-1","seq":1,"payload":"","status":"CLAIMED","attempts":0,"replay_count":0,"next_attempt_at":"2026-12-26T10:00:00Z","claimed_by":"scheduler","lease_expires_at":"2026-12-26T10:02:00Z","last_error":"","created_at":"2026-12-26T10:00:00Z","published_at":""},` +
	`{"id":"evt-2","type":"post.deleted","topic":"posts","key":"post-1","aggregate_id":"post-1","seq":2,"payload":"","status":"CLAIMED","attempts":0,"replay_count":0,"next_attempt_at":"2026-12-26T10:00:00Z","claimed_by":"scheduler","lease_expires_at":"2026-12-26T10:02:00Z","last_error":"","created_at":"2026-12-26T10:00:01Z","published_at":""},` +
	`{"id":"evt-3","type":"user.interacted","topic":"user-interacted","key":"user-1","aggregate_id":"user-1","seq":1,"payload":"{\"userId\":\"user-1\",\"postId\":\"post-1\",\"kind\":\"view\"}","status":"CLAIMED","attempts":0,"replay_count":0,"next_attempt_at":"2026-12-26T10:00:00Z","claimed_by":"scheduler","lease_expires_at":"2026-12-26T10:02:00Z","last_error":"","created_at":"2026-12-26T10:00:02Z","published_at":""}` +
	`]}`

func TestRegistry(t *testing.T) {
	registry := jobs.NewRegistry()
	for _, name := range []string{jobs.OutboxRelayName, jobs.SessionCleanupName, jobs.PostIndexCleanupName, jobs.InteractionCleanupName} {
		job, ok := registry.Lookup(name)
		if !ok || job.Name() != name {
			t.Fatalf("lookup failed for %q", name)
		}
	}
	if _, ok := registry.Lookup("unknown"); ok {
		t.Fatal("unknown job must not resolve")
	}
}

func TestSessionCleanupPostsExpectedRequest(t *testing.T) {
	var body map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/sessions/cleanup" {
			t.Errorf("path: got %q", r.URL.Path)
		}
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Error(err)
		}
		_, _ = io.WriteString(w, `{"deleted":7}`)
	}))
	defer server.Close()

	job := jobs.SessionCleanup{}
	result, err := job.Run(context.Background(), clientsFor(server.URL, nil), params())
	if err != nil {
		t.Fatal(err)
	}
	if body["batch_limit"] != float64(1000) || len(body) != 1 {
		t.Fatalf("unexpected body: %v", body)
	}
	if result.Deleted != 7 {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestPostIndexCleanupPostsExpectedRequest(t *testing.T) {
	var body map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/ai/post-index-events/cleanup" {
			t.Errorf("path: got %q", r.URL.Path)
		}
		if r.Header.Get("x-api-key") != "local-dev-api-key-16-chars" {
			t.Errorf("missing api key header")
		}
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Error(err)
		}
		_, _ = io.WriteString(w, `{"deleted":42}`)
	}))
	defer server.Close()

	p := params()
	p.PostIndexCleanupBatchLimit = 250
	p.PostIndexCleanupRetentionDays = 7
	job := jobs.PostIndexCleanup{}
	result, err := job.Run(context.Background(), clientsFor(server.URL, nil), p)
	if err != nil {
		t.Fatal(err)
	}
	if body["batch_limit"] != float64(250) || body["retention_days"] != float64(7) || len(body) != 2 {
		t.Fatalf("unexpected body: %v", body)
	}
	if result.Deleted != 42 {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestInteractionCleanupPostsExpectedRequest(t *testing.T) {
	var body map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/ai/interaction-events/cleanup" {
			t.Errorf("path: got %q", r.URL.Path)
		}
		if r.Header.Get("x-api-key") != "local-dev-api-key-16-chars" {
			t.Errorf("missing api key header")
		}
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Error(err)
		}
		_, _ = io.WriteString(w, `{"deleted":17}`)
	}))
	defer server.Close()

	p := params()
	p.InteractionCleanupBatchLimit = 500
	p.InteractionCleanupRetentionDays = 14
	job := jobs.InteractionCleanup{}
	result, err := job.Run(context.Background(), clientsFor(server.URL, nil), p)
	if err != nil {
		t.Fatal(err)
	}
	if body["batch_limit"] != float64(500) || body["retention_days"] != float64(14) || len(body) != 2 {
		t.Fatalf("unexpected body: %v", body)
	}
	if result.Deleted != 17 {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestOutboxRelayPublishesAndMarksBatch(t *testing.T) {
	content := &outboxServer{eventsJSON: sampleBatch}
	server := httptest.NewServer(content.handler())
	defer server.Close()
	pub := &fakePublisher{}

	job := jobs.OutboxRelay{}
	result, err := job.Run(context.Background(), clientsFor(server.URL, pub), params())
	if err != nil {
		t.Fatal(err)
	}
	if result.Claimed != 3 || result.Published != 3 || result.Failed != 0 {
		t.Fatalf("unexpected result: %+v", result)
	}

	if len(pub.attempts) != 3 {
		t.Fatalf("publish attempts = %d, want 3", len(pub.attempts))
	}
	first := pub.attempts[0]
	if first.Topic != "posts" || string(first.Key) != "post-1" || string(first.Value) != "post-1" {
		t.Fatalf("unexpected first message: %+v", first)
	}
	if got := headerValue(first, "outbox_id"); got != "evt-1" {
		t.Fatalf("outbox_id header = %q, want evt-1", got)
	}
	if got := headerValue(first, "seq"); got != "1" {
		t.Fatalf("seq header = %q, want 1", got)
	}
	second := pub.attempts[1]
	if second.Value != nil {
		t.Fatalf("post.deleted must publish a tombstone, got value %q", second.Value)
	}
	third := pub.attempts[2]
	if third.Topic != "user-interacted" || string(third.Key) != "user-1" ||
		string(third.Value) != `{"userId":"user-1","postId":"post-1","kind":"view"}` {
		t.Fatalf("unexpected third message: %+v", third)
	}

	claims := content.callsWith("/api/v1/outbox/claim")
	if len(claims) != 1 {
		t.Fatalf("claim calls = %d, want 1", len(claims))
	}
	claimBody := claims[0].Body
	claimedBy, _ := claimBody["claimed_by"].(string)
	if !strings.HasPrefix(claimedBy, "scheduler-") || claimedBy == "scheduler" {
		t.Fatalf("claimed_by = %q, want per-run scheduler- identity", claimedBy)
	}
	if claimBody["lease_seconds"] != float64(120) || claimBody["limit"] != float64(100) {
		t.Fatalf("unexpected claim body: %v", claimBody)
	}

	published := content.callsWith("/mark-published")
	if len(published) != 3 {
		t.Fatalf("mark-published calls = %d, want 3: %+v", len(published), content.calls)
	}
	for i, wantID := range []string{"evt-1", "evt-2", "evt-3"} {
		if !strings.Contains(published[i].Path, "/"+wantID+"/") {
			t.Fatalf("mark-published %d path = %q, want event %s", i, published[i].Path, wantID)
		}
		if published[i].Body["claimed_by"] != claimedBy {
			t.Fatalf("mark-published %d claimed_by = %v, want claim identity %q", i, published[i].Body["claimed_by"], claimedBy)
		}
	}
	if failed := content.callsWith("/mark-failed"); len(failed) != 0 {
		t.Fatalf("mark-failed calls = %d, want 0", len(failed))
	}
}

func headerValue(msg jobs.Message, key string) string {
	for _, header := range msg.Headers {
		if header.Key == key {
			return string(header.Value)
		}
	}
	return ""
}

func TestOutboxRelayEmptyBatch(t *testing.T) {
	content := &outboxServer{eventsJSON: `{"events":[]}`}
	server := httptest.NewServer(content.handler())
	defer server.Close()
	pub := &fakePublisher{}

	result, err := jobs.OutboxRelay{}.Run(context.Background(), clientsFor(server.URL, pub), params())
	if err != nil {
		t.Fatal(err)
	}
	if result.Claimed != 0 || result.Published != 0 || len(pub.attempts) != 0 {
		t.Fatalf("unexpected empty-batch outcome: %+v attempts=%d", result, len(pub.attempts))
	}
	if marks := content.callsWith("/mark-published"); len(marks) != 0 {
		t.Fatalf("mark calls = %d, want 0", len(marks))
	}
}

func TestOutboxRelayPublishFailureStopsBatch(t *testing.T) {
	content := &outboxServer{eventsJSON: sampleBatch}
	server := httptest.NewServer(content.handler())
	defer server.Close()
	pub := &fakePublisher{failAt: 2, err: errors.New("kafka down")}

	result, err := jobs.OutboxRelay{}.Run(context.Background(), clientsFor(server.URL, pub), params())
	if err == nil || !strings.Contains(err.Error(), "kafka down") {
		t.Fatalf("expected publish error, got %v", err)
	}
	if result.Claimed != 3 || result.Published != 1 || result.Failed != 1 {
		t.Fatalf("unexpected result: %+v", result)
	}
	if len(pub.attempts) != 2 {
		t.Fatalf("publish attempts = %d, want 2 (third event untouched)", len(pub.attempts))
	}
	failed := content.callsWith("/mark-failed")
	if len(failed) != 1 || !strings.Contains(failed[0].Path, "/evt-2/") {
		t.Fatalf("mark-failed calls = %+v, want only evt-2", failed)
	}
	if detail, _ := failed[0].Body["error"].(string); !strings.Contains(detail, "kafka down") {
		t.Fatalf("mark-failed error = %q, want kafka down", detail)
	}
	for _, call := range content.calls {
		if strings.Contains(call.Path, "evt-3") {
			t.Fatalf("evt-3 must stay claimed, got call %q", call.Path)
		}
	}
}

func TestOutboxRelayLongPublishErrorTruncated(t *testing.T) {
	content := &outboxServer{eventsJSON: sampleBatch}
	server := httptest.NewServer(content.handler())
	defer server.Close()
	longErr := errors.New(strings.Repeat("x", 600))
	pub := &fakePublisher{failAt: 1, err: longErr}

	job := jobs.OutboxRelay{}
	if _, err := job.Run(context.Background(), clientsFor(server.URL, pub), params()); err == nil {
		t.Fatal("expected publish error")
	}
	failed := content.callsWith("/mark-failed")
	if len(failed) != 1 {
		t.Fatalf("mark-failed calls = %d, want 1", len(failed))
	}
	if detail, _ := failed[0].Body["error"].(string); len([]rune(detail)) != 512 {
		t.Fatalf("mark-failed error length = %d runes, want 512", len([]rune(detail)))
	}
}

func TestOutboxRelayMarkFailedFailure(t *testing.T) {
	content := &outboxServer{eventsJSON: sampleBatch, failedStatus: http.StatusInternalServerError}
	server := httptest.NewServer(content.handler())
	defer server.Close()
	pub := &fakePublisher{failAt: 1, err: errors.New("kafka down")}

	result, err := jobs.OutboxRelay{}.Run(context.Background(), clientsFor(server.URL, pub), params())
	if err == nil {
		t.Fatal("expected a combined error")
	}
	if result.Failed != 0 || result.Published != 0 {
		t.Fatalf("unexpected result: %+v", result)
	}
	if len(pub.attempts) != 1 {
		t.Fatalf("publish attempts = %d, want 1", len(pub.attempts))
	}
}

func TestOutboxRelayMarkPublishedFailureStopsBatch(t *testing.T) {
	content := &outboxServer{eventsJSON: sampleBatch, publishedStatus: http.StatusConflict}
	server := httptest.NewServer(content.handler())
	defer server.Close()
	pub := &fakePublisher{}

	result, err := jobs.OutboxRelay{}.Run(context.Background(), clientsFor(server.URL, pub), params())
	if err == nil {
		t.Fatal("expected mark-published error")
	}
	if result.Published != 0 || len(pub.attempts) != 1 {
		t.Fatalf("unexpected outcome: %+v attempts=%d", result, len(pub.attempts))
	}
}

func TestOutboxRelayInvalidEventMarksFailedWithoutPublish(t *testing.T) {
	cases := map[string]string{
		"unknown topic":                         `{"id":"evt-9","type":"post.created","topic":"bogus","key":"post-9","aggregate_id":"post-9","seq":1,"payload":"{}","status":"CLAIMED","attempts":0,"replay_count":0,"next_attempt_at":"2026-12-26T10:00:00Z","claimed_by":"scheduler","lease_expires_at":"2026-12-26T10:02:00Z","last_error":"","created_at":"2026-12-26T10:00:00Z","published_at":""}`,
		"empty key":                             `{"id":"evt-9","type":"post.created","topic":"posts","key":"","aggregate_id":"post-9","seq":1,"payload":"{}","status":"CLAIMED","attempts":0,"replay_count":0,"next_attempt_at":"2026-12-26T10:00:00Z","claimed_by":"scheduler","lease_expires_at":"2026-12-26T10:02:00Z","last_error":"","created_at":"2026-12-26T10:00:00Z","published_at":""}`,
		"empty payload on an interaction event": `{"id":"evt-9","type":"user.interacted","topic":"user-interacted","key":"user-9","aggregate_id":"user-9","seq":1,"payload":"","status":"CLAIMED","attempts":0,"replay_count":0,"next_attempt_at":"2026-12-26T10:00:00Z","claimed_by":"scheduler","lease_expires_at":"2026-12-26T10:02:00Z","last_error":"","created_at":"2026-12-26T10:00:00Z","published_at":""}`,
	}
	for name, event := range cases {
		t.Run(name, func(t *testing.T) {
			content := &outboxServer{eventsJSON: `{"events":[` + event + `]}`}
			server := httptest.NewServer(content.handler())
			defer server.Close()
			pub := &fakePublisher{}

			result, err := jobs.OutboxRelay{}.Run(context.Background(), clientsFor(server.URL, pub), params())
			if err == nil {
				t.Fatal("expected validation error")
			}
			if len(pub.attempts) != 0 {
				t.Fatalf("invalid event must not publish, attempts=%d", len(pub.attempts))
			}
			if result.Failed != 1 {
				t.Fatalf("unexpected result: %+v", result)
			}
			if failed := content.callsWith("/mark-failed"); len(failed) != 1 {
				t.Fatalf("mark-failed calls = %d, want 1", len(failed))
			}
		})
	}
}

func drainEvent(id string, seq int) string {
	return `{"id":` + jsonString(id) + `,"type":"post.created","topic":"posts","key":"post-1","aggregate_id":"post-1","seq":` + jsonNumber(seq) +
		`,"payload":"","status":"CLAIMED","attempts":0,"replay_count":0,"next_attempt_at":"2026-12-26T10:00:00Z","claimed_by":"scheduler","lease_expires_at":"2026-12-26T10:02:00Z","last_error":"","created_at":"2026-12-26T10:00:00Z","published_at":""}`
}

func jsonString(value string) string {
	raw, _ := json.Marshal(value)
	return string(raw)
}

func jsonNumber(value int) string {
	raw, _ := json.Marshal(value)
	return string(raw)
}

func batchOf(events ...string) string {
	return `{"events":[` + strings.Join(events, ",") + `]}`
}

func paramsWithLimit(limit int) jobs.Parameters {
	p := params()
	p.OutboxBatchLimit = limit
	return p
}

func TestOutboxRelayDrainsMultipleBatches(t *testing.T) {
	content := &outboxServer{batches: []string{
		batchOf(drainEvent("evt-1", 1), drainEvent("evt-2", 2)),
		batchOf(drainEvent("evt-3", 3)),
	}}
	server := httptest.NewServer(content.handler())
	defer server.Close()
	pub := &fakePublisher{}

	job := jobs.OutboxRelay{}
	result, err := job.Run(context.Background(), clientsFor(server.URL, pub), paramsWithLimit(2))
	if err != nil {
		t.Fatal(err)
	}
	if result.Claimed != 3 || result.Published != 3 || result.Failed != 0 {
		t.Fatalf("unexpected result: %+v", result)
	}
	if claims := content.callsWith("/api/v1/outbox/claim"); len(claims) != 2 {
		t.Fatalf("claim calls = %d, want 2 (short batch stops the drain)", len(claims))
	}
}

func TestOutboxRelayDrainsExactLimitThenEmpty(t *testing.T) {
	content := &outboxServer{batches: []string{
		batchOf(drainEvent("evt-1", 1), drainEvent("evt-2", 2)),
		batchOf(drainEvent("evt-3", 3), drainEvent("evt-4", 4)),
		`{"events":[]}`,
	}}
	server := httptest.NewServer(content.handler())
	defer server.Close()
	pub := &fakePublisher{}

	job := jobs.OutboxRelay{}
	result, err := job.Run(context.Background(), clientsFor(server.URL, pub), paramsWithLimit(2))
	if err != nil {
		t.Fatal(err)
	}
	if result.Claimed != 4 || result.Published != 4 {
		t.Fatalf("unexpected result: %+v", result)
	}
	if claims := content.callsWith("/api/v1/outbox/claim"); len(claims) != 3 {
		t.Fatalf("claim calls = %d, want 3 (exact-limit batches keep draining)", len(claims))
	}
}

func TestOutboxRelayDrainFailureInLaterBatchStops(t *testing.T) {
	content := &outboxServer{batches: []string{
		batchOf(drainEvent("evt-1", 1), drainEvent("evt-2", 2)),
		batchOf(drainEvent("evt-3", 3), drainEvent("evt-4", 4)),
		batchOf(drainEvent("evt-5", 5)),
	}}
	server := httptest.NewServer(content.handler())
	defer server.Close()
	pub := &fakePublisher{failAt: 3, err: errors.New("kafka down")}

	job := jobs.OutboxRelay{}
	result, err := job.Run(context.Background(), clientsFor(server.URL, pub), paramsWithLimit(2))
	if err == nil {
		t.Fatal("expected publish error")
	}
	if result.Claimed != 4 || result.Published != 2 || result.Failed != 1 {
		t.Fatalf("unexpected result: %+v", result)
	}
	if claims := content.callsWith("/api/v1/outbox/claim"); len(claims) != 2 {
		t.Fatalf("claim calls = %d, want 2 (no claim after failure)", len(claims))
	}
}

type cancelAfterMarkPoster struct {
	inner contracts.Poster
	after func(path string)
}

func (p cancelAfterMarkPoster) Post(ctx context.Context, path string, body any) ([]byte, error) {
	raw, err := p.inner.Post(ctx, path, body)
	if err == nil && p.after != nil {
		p.after(path)
	}
	return raw, err
}

func TestOutboxRelayDrainStopsCleanlyOnContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	content := &outboxServer{batches: []string{
		batchOf(drainEvent("evt-1", 1), drainEvent("evt-2", 2)),
		batchOf(drainEvent("evt-3", 3), drainEvent("evt-4", 4)),
	}}
	server := httptest.NewServer(content.handler())
	defer server.Close()
	pub := &fakePublisher{}
	clients := clientsFor(server.URL, pub)
	clients.Content = cancelAfterMarkPoster{
		inner: clients.Content,
		after: func(path string) {
			if strings.Contains(path, "/evt-2/mark-published") {
				cancel()
			}
		},
	}

	job := jobs.OutboxRelay{}
	result, err := job.Run(ctx, clients, paramsWithLimit(2))
	if err != nil {
		t.Fatalf("context cancel between batches must stop cleanly: %v", err)
	}
	if result.Claimed != 2 || result.Published != 2 {
		t.Fatalf("unexpected result: %+v", result)
	}
	if claims := content.callsWith("/api/v1/outbox/claim"); len(claims) != 1 {
		t.Fatalf("claim calls = %d, want 1", len(claims))
	}
}

func TestOutboxRelayMissingPublisher(t *testing.T) {
	content := &outboxServer{eventsJSON: sampleBatch}
	server := httptest.NewServer(content.handler())
	defer server.Close()

	result, err := jobs.OutboxRelay{}.Run(context.Background(), clientsFor(server.URL, nil), params())
	if err == nil {
		t.Fatal("expected missing-publisher error")
	}
	if result.Claimed != 3 {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestJobsPropagateFailures(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()
	all := []jobs.Job{jobs.SessionCleanup{}, jobs.OutboxRelay{}, jobs.PostIndexCleanup{}, jobs.InteractionCleanup{}}
	for _, job := range all {
		if _, err := job.Run(context.Background(), clientsFor(server.URL, &fakePublisher{}), params()); err == nil {
			t.Fatalf("%s must propagate a non-2xx response", job.Name())
		}
	}
}

func TestJobsRejectMalformedResponses(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "not-json")
	}))
	defer server.Close()
	all := []jobs.Job{jobs.SessionCleanup{}, jobs.OutboxRelay{}, jobs.PostIndexCleanup{}, jobs.InteractionCleanup{}}
	for _, job := range all {
		if _, err := job.Run(context.Background(), clientsFor(server.URL, &fakePublisher{}), params()); err == nil {
			t.Fatalf("%s must reject a malformed response", job.Name())
		}
	}
}
