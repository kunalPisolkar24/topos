package payments_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers/contracts"
	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers/payments"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/usersclient"
)

type captured struct {
	path   string
	header http.Header
	body   []byte
	status int
	reply  string
}

func server(t *testing.T, cap *captured) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cap.path = r.URL.Path
		cap.header = r.Header.Clone()
		cap.body, _ = io.ReadAll(r.Body)
		if cap.status != 0 {
			w.WriteHeader(cap.status)
		}
		reply := cap.reply
		if reply == "" {
			reply = `{"inserted":true}`
		}
		_, _ = w.Write([]byte(reply))
	}))
}

func paymentsConsumer(url string) *payments.Payments {
	return payments.NewPayments(usersclient.New(usersclient.Dependencies{BaseURL: url, APIKey: "local-dev-api-key-16-chars", Telemetry: observability.NullTelemetry{}}), "sandbox", nil)
}

func TestPaymentsHandleMapsAttributes(t *testing.T) {
	cap := &captured{}
	srv := server(t, cap)
	defer srv.Close()

	userID := uuid.New()
	body := `{"event_id":"evt_1","event_type":"subscription.created","occurred_at":"2026-12-07T10:00:00Z","data":{"id":"sub_1","status":"active"}}`
	msg := contracts.Message{
		ID: "m1", Body: []byte(body),
		Attributes: map[string]string{
			"source": "paddle", "event_id": "evt_1", "event_type": "subscription.created",
			"occurred_at": "2026-12-07T10:00:00Z", "user_id": userID.String(),
			"customer_id": "ctm_1", "subscription_id": "sub_1",
		},
	}
	if err := paymentsConsumer(srv.URL).Handle(context.Background(), msg); err != nil {
		t.Fatal(err)
	}
	if cap.path != "/users.v1.PaymentWorkerService/IngestEvent" {
		t.Fatalf("path = %s", cap.path)
	}
	if cap.header.Get("x-api-key") != "local-dev-api-key-16-chars" || cap.header.Get("Connect-Protocol-Version") != "1" {
		t.Fatalf("headers = %v", cap.header)
	}
	var request struct {
		EventID        string `json:"eventId"`
		Environment    string `json:"environment"`
		EventType      string `json:"eventType"`
		OccurredAt     string `json:"occurredAt"`
		UserID         string `json:"userId"`
		CustomerID     string `json:"customerId"`
		SubscriptionID string `json:"subscriptionId"`
		Payload        string `json:"payload"`
	}
	if err := json.Unmarshal(cap.body, &request); err != nil {
		t.Fatal(err)
	}
	if request.EventID != "evt_1" || request.Environment != "sandbox" || request.EventType != "subscription.created" ||
		request.OccurredAt != "2026-12-07T10:00:00Z" || request.UserID != userID.String() ||
		request.CustomerID != "ctm_1" || request.SubscriptionID != "sub_1" {
		t.Fatalf("request = %+v", request)
	}
	raw, err := base64.StdEncoding.DecodeString(request.Payload)
	if err != nil || string(raw) != body {
		t.Fatalf("payload roundtrip = %q, %v", raw, err)
	}
}

func TestPaymentsHandleBodyFallbackAndPreviewUser(t *testing.T) {
	cap := &captured{}
	srv := server(t, cap)
	defer srv.Close()

	body := `{"event_id":"evt_2","event_type":"ping","occurred_at":"2026-12-07T10:00:00Z"}`
	msg := contracts.Message{
		ID: "m2", Body: []byte(body),
		Attributes: map[string]string{"user_id": "preview-123"},
	}
	if err := paymentsConsumer(srv.URL).Handle(context.Background(), msg); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(cap.body), "preview-123") || strings.Contains(string(cap.body), "userId") {
		t.Fatalf("non-uuid user_id must be omitted: %s", cap.body)
	}
}

func TestPaymentsHandleDropsUnmappable(t *testing.T) {
	srv := server(t, &captured{})
	defer srv.Close()
	consumer := paymentsConsumer(srv.URL)
	cases := []contracts.Message{
		{ID: "empty", Body: nil},
		{ID: "no-id", Body: []byte(`{}`)},
		{ID: "no-type", Body: []byte(`{"event_id":"e1"}`)},
		{ID: "bad-time", Body: []byte(`{"event_id":"e1","event_type":"ping","occurred_at":"soon"}`)},
		{ID: "no-time", Body: []byte(`{"event_id":"e1","event_type":"ping"}`)},
	}
	for _, msg := range cases {
		if err := consumer.Handle(context.Background(), msg); err != nil {
			t.Fatalf("message %s: unmappable messages are acked, got %v", msg.ID, err)
		}
	}
}

func TestPaymentsHandleDropsUsersInvalidArgument(t *testing.T) {
	cap := &captured{status: http.StatusBadRequest, reply: `{"code":"invalid_argument","message":"invalid payment request"}`}
	srv := server(t, cap)
	defer srv.Close()

	occurred := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	msg := contracts.Message{
		ID: "m-invalid", Body: []byte(`{}`),
		Attributes: map[string]string{
			"event_id": "evt_invalid", "event_type": "ping",
			"occurred_at": occurred.Format(time.RFC3339),
		},
	}
	if err := paymentsConsumer(srv.URL).Handle(context.Background(), msg); err != nil {
		t.Fatalf("users invalid_argument must be acked, got %v", err)
	}
}

func TestPaymentsHandlePropagatesUsersError(t *testing.T) {
	cap := &captured{status: http.StatusServiceUnavailable, reply: `{"code":"unavailable","message":"service unavailable"}`}
	srv := server(t, cap)
	defer srv.Close()

	occurred := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	msg := contracts.Message{
		ID: "m3", Body: []byte(`{}`),
		Attributes: map[string]string{
			"event_id": "evt_3", "event_type": "ping",
			"occurred_at": occurred.Format(time.RFC3339),
		},
	}
	if err := paymentsConsumer(srv.URL).Handle(context.Background(), msg); err == nil {
		t.Fatal("a users 5xx must fail the message")
	}
}
