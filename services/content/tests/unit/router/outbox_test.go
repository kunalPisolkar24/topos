package router_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go.uber.org/zap"

	eventmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/events"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	eventsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/events"
	"github.com/kunalPisolkar24/topos/services/content/internal/router"
)

type fakeOutboxRepo struct {
	publishedID string
	publishedBy string
	replayID    string
	deadInput   eventsrepo.DeadInput
}

var _ eventsrepo.EventRepository = (*fakeOutboxRepo)(nil)

func (f *fakeOutboxRepo) Append(_ context.Context, event eventmodels.OutboxEvent) (eventmodels.OutboxEvent, error) {
	return event, nil
}

func (f *fakeOutboxRepo) NextSeq(_ context.Context, _ string) (int64, error) { return 0, nil }

func (f *fakeOutboxRepo) Event(_ context.Context, _ string) (eventmodels.OutboxEvent, error) {
	return eventmodels.OutboxEvent{}, nil
}

func (f *fakeOutboxRepo) Claim(_ context.Context, _ eventsrepo.ClaimInput) ([]eventmodels.OutboxEvent, error) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	return []eventmodels.OutboxEvent{{
		ID:            "evt-1",
		Type:          eventmodels.EventTypePostDeleted,
		Topic:         eventmodels.TopicPosts,
		Key:           "post-1",
		AggregateID:   "post-1",
		Seq:           1,
		Status:        eventmodels.OutboxStatusClaimed,
		NextAttemptAt: now,
		ClaimedBy:     "scheduler",
		CreatedAt:     now,
	}}, nil
}

func (f *fakeOutboxRepo) MarkPublished(_ context.Context, id, claimedBy string) error {
	f.publishedID = id
	f.publishedBy = claimedBy
	return nil
}

func (f *fakeOutboxRepo) MarkFailed(_ context.Context, _ string, _ string, _ error) error {
	return nil
}

func (f *fakeOutboxRepo) ResetForReplay(_ context.Context, id string) error {
	f.replayID = id
	return nil
}

func (f *fakeOutboxRepo) ListDead(_ context.Context, in eventsrepo.DeadInput) (eventsrepo.DeadPage, error) {
	f.deadInput = in
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	return eventsrepo.DeadPage{
		Events: []eventmodels.OutboxEvent{{
			ID:            "evt-dead",
			Type:          eventmodels.EventTypePostDeleted,
			Topic:         eventmodels.TopicPosts,
			Key:           "post-9",
			AggregateID:   "post-9",
			Seq:           4,
			Status:        eventmodels.OutboxStatusDead,
			Attempts:      eventmodels.MaxAttempts,
			LastError:     "boom",
			NextAttemptAt: now,
			CreatedAt:     now,
		}},
		Total:  1,
		Offset: in.Offset,
		Limit:  in.Limit,
	}, nil
}

func outboxServer(t *testing.T, repo *fakeOutboxRepo) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(router.New(router.Dependencies{
		APIKey:    testAPIKey,
		Events:    repo,
		Telemetry: observability.NullTelemetry{},
		Logger:    zap.NewNop(),
	}))
	t.Cleanup(srv.Close)
	return srv
}

func postOutbox(t *testing.T, url, apiKey string, body any) (int, []byte) {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		req.Header.Set("x-api-key", apiKey)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	var out bytes.Buffer
	if _, err := out.ReadFrom(resp.Body); err != nil {
		t.Fatalf("read response: %v", err)
	}
	return resp.StatusCode, out.Bytes()
}

func getOutbox(t *testing.T, url, apiKey string) (int, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if apiKey != "" {
		req.Header.Set("x-api-key", apiKey)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	var out bytes.Buffer
	if _, err := out.ReadFrom(resp.Body); err != nil {
		t.Fatalf("read response: %v", err)
	}
	return resp.StatusCode, out.Bytes()
}

func TestOutboxClaimRequiresAPIKey(t *testing.T) {
	srv := outboxServer(t, &fakeOutboxRepo{})
	body := map[string]any{"claimed_by": "scheduler", "lease_seconds": 30, "limit": 10}

	for _, apiKey := range []string{"", "wrong-key-0123456789abcd"} {
		status, raw := postOutbox(t, srv.URL+"/api/v1/outbox/claim", apiKey, body)
		if status != http.StatusUnauthorized {
			t.Fatalf("apiKey %q: status = %d, want 401: %s", apiKey, status, raw)
		}
	}
}

func TestOutboxClaimAndMarkPublished(t *testing.T) {
	repo := &fakeOutboxRepo{}
	srv := outboxServer(t, repo)

	status, raw := postOutbox(t, srv.URL+"/api/v1/outbox/claim", testAPIKey, map[string]any{
		"claimed_by": "scheduler", "lease_seconds": 30, "limit": 10,
	})
	if status != http.StatusOK {
		t.Fatalf("claim status = %d, want 200: %s", status, raw)
	}
	var claimed struct {
		Events []struct {
			ID string `json:"id"`
		} `json:"events"`
	}
	if err := json.Unmarshal(raw, &claimed); err != nil {
		t.Fatalf("decode claim: %v", err)
	}
	if len(claimed.Events) != 1 || claimed.Events[0].ID != "evt-1" {
		t.Fatalf("unexpected claim: %s", raw)
	}

	status, raw = postOutbox(t, srv.URL+"/api/v1/outbox/evt-1/mark-published", testAPIKey, map[string]any{
		"claimed_by": "scheduler",
	})
	if status != http.StatusOK {
		t.Fatalf("mark status = %d, want 200: %s", status, raw)
	}
	if repo.publishedID != "evt-1" || repo.publishedBy != "scheduler" {
		t.Fatalf("unexpected mark: %q by %q", repo.publishedID, repo.publishedBy)
	}
}

func TestOutboxReplayRoute(t *testing.T) {
	repo := &fakeOutboxRepo{}
	srv := outboxServer(t, repo)

	status, raw := postOutbox(t, srv.URL+"/api/v1/outbox/evt-9/replay", "", map[string]any{})
	if status != http.StatusUnauthorized {
		t.Fatalf("no api key: status = %d, want 401: %s", status, raw)
	}

	status, raw = postOutbox(t, srv.URL+"/api/v1/outbox/evt-9/replay", testAPIKey, map[string]any{})
	if status != http.StatusOK {
		t.Fatalf("replay status = %d, want 200: %s", status, raw)
	}
	if repo.replayID != "evt-9" {
		t.Fatalf("replay id = %q, want evt-9", repo.replayID)
	}
}

func TestOutboxDeadRoute(t *testing.T) {
	repo := &fakeOutboxRepo{}
	srv := outboxServer(t, repo)

	status, raw := getOutbox(t, srv.URL+"/api/v1/outbox/dead?offset=5&limit=10", "")
	if status != http.StatusUnauthorized {
		t.Fatalf("no api key: status = %d, want 401: %s", status, raw)
	}

	status, raw = getOutbox(t, srv.URL+"/api/v1/outbox/dead?offset=5&limit=10", "wrong-key-0123456789abcd")
	if status != http.StatusUnauthorized {
		t.Fatalf("wrong api key: status = %d, want 401: %s", status, raw)
	}

	status, raw = getOutbox(t, srv.URL+"/api/v1/outbox/dead?offset=5&limit=10", testAPIKey)
	if status != http.StatusOK {
		t.Fatalf("dead status = %d, want 200: %s", status, raw)
	}
	if repo.deadInput.Offset != 5 || repo.deadInput.Limit != 10 {
		t.Fatalf("dead input = %+v, want offset 5 limit 10", repo.deadInput)
	}
	var resp struct {
		Events []struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"events"`
		Total  int64 `json:"total"`
		Offset int   `json:"offset"`
		Limit  int   `json:"limit"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("decode dead: %v", err)
	}
	if resp.Total != 1 || resp.Offset != 5 || resp.Limit != 10 || len(resp.Events) != 1 ||
		resp.Events[0].ID != "evt-dead" || resp.Events[0].Status != "DEAD" {
		t.Fatalf("unexpected dead response: %s", raw)
	}
}
