package outbox_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	outboxhandlers "github.com/kunalPisolkar24/topos/services/content/internal/handlers/outbox"
	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	eventmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/events"
	eventsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/events"
)

type fakeEvents struct {
	claimFn func(eventsrepo.ClaimInput) ([]eventmodels.OutboxEvent, error)

	claimInput   eventsrepo.ClaimInput
	publishedID  string
	publishedBy  string
	publishedErr error
	failedID     string
	failedBy     string
	failedCause  error
	failedErr    error
	replayID     string
	replayErr    error
	deadInput    eventsrepo.DeadInput
	deadPage     eventsrepo.DeadPage
	deadErr      error
}

var _ eventsrepo.EventRepository = (*fakeEvents)(nil)

func (f *fakeEvents) Append(_ context.Context, event eventmodels.OutboxEvent) (eventmodels.OutboxEvent, error) {
	return event, nil
}

func (f *fakeEvents) NextSeq(_ context.Context, _ string) (int64, error) { return 0, nil }

func (f *fakeEvents) Event(_ context.Context, _ string) (eventmodels.OutboxEvent, error) {
	return eventmodels.OutboxEvent{}, nil
}

func (f *fakeEvents) Claim(_ context.Context, in eventsrepo.ClaimInput) ([]eventmodels.OutboxEvent, error) {
	f.claimInput = in
	if f.claimFn != nil {
		return f.claimFn(in)
	}
	return nil, nil
}

func (f *fakeEvents) MarkPublished(_ context.Context, id, claimedBy string) error {
	f.publishedID = id
	f.publishedBy = claimedBy
	return f.publishedErr
}

func (f *fakeEvents) MarkFailed(_ context.Context, id, claimedBy string, cause error) error {
	f.failedID = id
	f.failedBy = claimedBy
	f.failedCause = cause
	return f.failedErr
}

func (f *fakeEvents) ResetForReplay(_ context.Context, id string) error {
	f.replayID = id
	return f.replayErr
}

func (f *fakeEvents) ListDead(_ context.Context, in eventsrepo.DeadInput) (eventsrepo.DeadPage, error) {
	f.deadInput = in
	return f.deadPage, f.deadErr
}

func newServer(t *testing.T, repo eventsrepo.EventRepository) *httptest.Server {
	t.Helper()
	rest := outboxhandlers.NewREST(repo)
	r := gin.New()
	r.GET("/api/v1/outbox/dead", rest.Dead)
	r.POST("/api/v1/outbox/claim", rest.Claim)
	r.POST("/api/v1/outbox/:id/mark-published", rest.MarkPublished)
	r.POST("/api/v1/outbox/:id/mark-failed", rest.MarkFailed)
	r.POST("/api/v1/outbox/:id/replay", rest.Replay)
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv
}

func postJSON(t *testing.T, url string, body any) (int, []byte) {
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

func getJSON(t *testing.T, url string) (int, []byte) {
	t.Helper()
	resp, err := http.Get(url)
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

func sampleEvent() eventmodels.OutboxEvent {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	lease := now.Add(30 * time.Second)
	return eventmodels.OutboxEvent{
		ID:             "evt-1",
		Type:           eventmodels.EventTypePostDeleted,
		Topic:          eventmodels.TopicPosts,
		Key:            "post-1",
		AggregateID:    "post-1",
		Seq:            3,
		PayloadJSON:    `{"postId":"post-1"}`,
		Status:         eventmodels.OutboxStatusClaimed,
		Attempts:       1,
		NextAttemptAt:  now,
		ClaimedBy:      "scheduler",
		LeaseExpiresAt: &lease,
		CreatedAt:      now,
	}
}

func TestClaimMapsEvents(t *testing.T) {
	fake := &fakeEvents{claimFn: func(eventsrepo.ClaimInput) ([]eventmodels.OutboxEvent, error) {
		return []eventmodels.OutboxEvent{sampleEvent()}, nil
	}}
	srv := newServer(t, fake)

	status, raw := postJSON(t, srv.URL+"/api/v1/outbox/claim", map[string]any{
		"claimed_by": "scheduler", "lease_seconds": 30, "limit": 10,
	})
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", status, raw)
	}
	if fake.claimInput.ClaimedBy != "scheduler" || fake.claimInput.Lease != 30*time.Second || fake.claimInput.Limit != 10 {
		t.Fatalf("unexpected claim input: %+v", fake.claimInput)
	}
	var resp struct {
		Events []struct {
			ID      string `json:"id"`
			Type    string `json:"type"`
			Topic   string `json:"topic"`
			Key     string `json:"key"`
			Seq     int64  `json:"seq"`
			Payload string `json:"payload"`
			Status  string `json:"status"`
		} `json:"events"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(resp.Events) != 1 {
		t.Fatalf("events = %+v, want one", resp.Events)
	}
	got := resp.Events[0]
	if got.ID != "evt-1" || got.Type != "post.deleted" || got.Topic != "posts" || got.Key != "post-1" ||
		got.Seq != 3 || got.Payload != `{"postId":"post-1"}` || got.Status != "CLAIMED" {
		t.Fatalf("unexpected event: %+v", got)
	}
}

func TestClaimEmptyReturnsEmptyArray(t *testing.T) {
	srv := newServer(t, &fakeEvents{})

	status, raw := postJSON(t, srv.URL+"/api/v1/outbox/claim", map[string]any{
		"claimed_by": "scheduler", "lease_seconds": 30, "limit": 10,
	})
	if status != http.StatusOK || string(raw) != `{"events":[]}` {
		t.Fatalf("status = %d body = %s, want 200 empty events", status, raw)
	}
}

func TestClaimValidationErrorIsBadRequest(t *testing.T) {
	fake := &fakeEvents{claimFn: func(eventsrepo.ClaimInput) ([]eventmodels.OutboxEvent, error) {
		return nil, &eventmodels.ValidationError{Field: "claimed_by", Reason: "must not be empty"}
	}}
	srv := newServer(t, fake)

	status, raw := postJSON(t, srv.URL+"/api/v1/outbox/claim", map[string]any{
		"claimed_by": "", "lease_seconds": 30, "limit": 10,
	})
	if status != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400: %s", status, raw)
	}
	var body struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(raw, &body); err != nil || body.Code != "INVALID_ARGUMENT" {
		t.Fatalf("code = %q err = %v, want INVALID_ARGUMENT", body.Code, err)
	}
}

func TestClaimMalformedJSONIsBadRequest(t *testing.T) {
	srv := newServer(t, &fakeEvents{})

	req, err := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/outbox/claim", bytes.NewReader([]byte("{")))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
}

func TestMarkPublishedRecordsClaimOwner(t *testing.T) {
	fake := &fakeEvents{}
	srv := newServer(t, fake)

	status, raw := postJSON(t, srv.URL+"/api/v1/outbox/evt-9/mark-published", map[string]any{"claimed_by": "scheduler"})
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", status, raw)
	}
	if fake.publishedID != "evt-9" || fake.publishedBy != "scheduler" {
		t.Fatalf("unexpected mark: %q by %q", fake.publishedID, fake.publishedBy)
	}
}

func TestMarkPublishedStaleClaimIsPreconditionFailed(t *testing.T) {
	fake := &fakeEvents{publishedErr: fmt.Errorf("%w: stale outbox claim for event evt-9", models.ErrConflict)}
	srv := newServer(t, fake)

	status, raw := postJSON(t, srv.URL+"/api/v1/outbox/evt-9/mark-published", map[string]any{"claimed_by": "other"})
	if status != http.StatusPreconditionFailed {
		t.Fatalf("status = %d, want 412: %s", status, raw)
	}
	var body struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(raw, &body); err != nil || body.Code != "FAILED_PRECONDITION" {
		t.Fatalf("code = %q err = %v, want FAILED_PRECONDITION", body.Code, err)
	}
}

func TestMarkFailedCapturesCause(t *testing.T) {
	fake := &fakeEvents{}
	srv := newServer(t, fake)

	status, raw := postJSON(t, srv.URL+"/api/v1/outbox/evt-9/mark-failed", map[string]any{
		"claimed_by": "scheduler", "error": "boom",
	})
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", status, raw)
	}
	if fake.failedID != "evt-9" || fake.failedBy != "scheduler" || fake.failedCause == nil || fake.failedCause.Error() != "boom" {
		t.Fatalf("unexpected failure mark: %q by %q cause %v", fake.failedID, fake.failedBy, fake.failedCause)
	}

	status, raw = postJSON(t, srv.URL+"/api/v1/outbox/evt-9/mark-failed", map[string]any{"claimed_by": "scheduler"})
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", status, raw)
	}
	if fake.failedCause != nil {
		t.Fatalf("empty error must pass a nil cause, got %v", fake.failedCause)
	}
}

func TestReplayDeadEventNeedsNoBody(t *testing.T) {
	fake := &fakeEvents{}
	srv := newServer(t, fake)

	req, err := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/outbox/evt-9/replay", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	var body bytes.Buffer
	if _, err := body.ReadFrom(resp.Body); err != nil {
		t.Fatalf("read response: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", resp.StatusCode, body.String())
	}
	var replayed struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	if err := json.Unmarshal(body.Bytes(), &replayed); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if replayed.ID != "evt-9" || replayed.Status != "PENDING" {
		t.Fatalf("unexpected replay response: %+v", replayed)
	}
	if fake.replayID != "evt-9" {
		t.Fatalf("replay id = %q, want evt-9", fake.replayID)
	}
}

func TestReplayNotDeadIsPreconditionFailed(t *testing.T) {
	fake := &fakeEvents{replayErr: fmt.Errorf("%w: outbox event evt-9 is PENDING, not DEAD", models.ErrConflict)}
	srv := newServer(t, fake)

	status, raw := postJSON(t, srv.URL+"/api/v1/outbox/evt-9/replay", map[string]any{})
	if status != http.StatusPreconditionFailed {
		t.Fatalf("status = %d, want 412: %s", status, raw)
	}
	var body struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(raw, &body); err != nil || body.Code != "FAILED_PRECONDITION" {
		t.Fatalf("code = %q err = %v, want FAILED_PRECONDITION", body.Code, err)
	}
}

func TestReplayMissingIsNotFound(t *testing.T) {
	fake := &fakeEvents{replayErr: fmt.Errorf("%w: outbox event", models.ErrNotFound)}
	srv := newServer(t, fake)

	status, raw := postJSON(t, srv.URL+"/api/v1/outbox/missing/replay", map[string]any{})
	if status != http.StatusNotFound {
		t.Fatalf("status = %d, want 404: %s", status, raw)
	}
}

func TestDeadMapsEventsWithPagination(t *testing.T) {
	dead := sampleEvent()
	dead.Status = eventmodels.OutboxStatusDead
	dead.Attempts = eventmodels.MaxAttempts
	dead.LastError = "boom"
	fake := &fakeEvents{deadPage: eventsrepo.DeadPage{
		Events: []eventmodels.OutboxEvent{dead},
		Total:  7,
		Offset: 2,
		Limit:  10,
	}}
	srv := newServer(t, fake)

	status, raw := getJSON(t, srv.URL+"/api/v1/outbox/dead?offset=2&limit=10")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", status, raw)
	}
	if fake.deadInput.Offset != 2 || fake.deadInput.Limit != 10 {
		t.Fatalf("unexpected dead input: %+v", fake.deadInput)
	}
	var resp struct {
		Events []struct {
			ID        string `json:"id"`
			Status    string `json:"status"`
			LastError string `json:"last_error"`
			Attempts  int    `json:"attempts"`
		} `json:"events"`
		Total  int64 `json:"total"`
		Offset int   `json:"offset"`
		Limit  int   `json:"limit"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Total != 7 || resp.Offset != 2 || resp.Limit != 10 || len(resp.Events) != 1 {
		t.Fatalf("unexpected response: %+v", resp)
	}
	got := resp.Events[0]
	if got.ID != "evt-1" || got.Status != "DEAD" || got.LastError != "boom" || got.Attempts != eventmodels.MaxAttempts {
		t.Fatalf("unexpected event: %+v", got)
	}
}

func TestDeadEmptyReturnsEmptyArray(t *testing.T) {
	fake := &fakeEvents{deadPage: eventsrepo.DeadPage{Total: 0, Offset: 0, Limit: 50}}
	srv := newServer(t, fake)

	status, raw := getJSON(t, srv.URL+"/api/v1/outbox/dead")
	if status != http.StatusOK || string(raw) != `{"events":[],"total":0,"offset":0,"limit":50}` {
		t.Fatalf("status = %d body = %s, want 200 empty dead page", status, raw)
	}
	if fake.deadInput.Offset != 0 || fake.deadInput.Limit != 0 {
		t.Fatalf("unexpected dead input: %+v", fake.deadInput)
	}
}

func TestDeadNonNumericQueryIsBadRequest(t *testing.T) {
	srv := newServer(t, &fakeEvents{})

	for _, query := range []string{"offset=abc", "limit=1.5"} {
		status, raw := getJSON(t, srv.URL+"/api/v1/outbox/dead?"+query)
		if status != http.StatusBadRequest {
			t.Fatalf("%s: status = %d, want 400: %s", query, status, raw)
		}
		var body struct {
			Code string `json:"code"`
		}
		if err := json.Unmarshal(raw, &body); err != nil || body.Code != "INVALID_ARGUMENT" {
			t.Fatalf("%s: code = %q err = %v, want INVALID_ARGUMENT", query, body.Code, err)
		}
	}
}

func TestNilRepositoryIsUnimplemented(t *testing.T) {
	srv := newServer(t, nil)

	status, _ := postJSON(t, srv.URL+"/api/v1/outbox/claim", map[string]any{
		"claimed_by": "scheduler", "lease_seconds": 30, "limit": 10,
	})
	if status != http.StatusNotImplemented {
		t.Fatalf("status = %d, want 501", status)
	}

	status, _ = postJSON(t, srv.URL+"/api/v1/outbox/evt-9/replay", map[string]any{})
	if status != http.StatusNotImplemented {
		t.Fatalf("replay status = %d, want 501", status)
	}

	status, _ = getJSON(t, srv.URL+"/api/v1/outbox/dead")
	if status != http.StatusNotImplemented {
		t.Fatalf("dead status = %d, want 501", status)
	}
}
