//go:build integration

package jobs_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/contracts"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/outbox"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/clients/content"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/kafkaproducer"
	"github.com/kunalPisolkar24/topos/services/scheduler/tests/integration/support"
)

type contentStub struct {
	mu        sync.Mutex
	claims    int
	markPath  string
	markedBy  string
	claimJSON string
}

func (s *contentStub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch {
	case r.URL.Path == "/api/v1/outbox/claim":
		s.mu.Lock()
		s.claims++
		claims := s.claims
		s.mu.Unlock()
		if claims > 1 {
			_, _ = w.Write([]byte(`{"events":[]}`))
			return
		}
		_, _ = w.Write([]byte(s.claimJSON))
	case strings.HasSuffix(r.URL.Path, "/mark-published"):
		var body struct {
			ClaimedBy string `json:"claimed_by"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		s.mu.Lock()
		s.markPath = r.URL.Path
		s.markedBy = body.ClaimedBy
		s.mu.Unlock()
		_, _ = w.Write([]byte(`{}`))
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (s *contentStub) marked() (string, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.markPath, s.markedBy
}

func TestOutboxRelayPublishesToRealKafka(t *testing.T) {
	brokers := support.StartRedpanda(t)
	stub := &contentStub{claimJSON: `{"events":[{"id":"evt-1","type":"post.created","topic":"posts","key":"post-1","aggregate_id":"post-1","seq":1,"payload":"{\"postId\":\"post-1\",\"title\":\"T\",\"body\":\"B\"}","status":"CLAIMED","attempts":0,"replay_count":0,"next_attempt_at":"2026-12-26T10:00:00Z","claimed_by":"scheduler","lease_expires_at":"2026-12-26T10:02:00Z","last_error":"","created_at":"2026-12-26T10:00:00Z","published_at":""}]}`}
	server := httptest.NewServer(stub)
	defer server.Close()

	producer, err := kafkaproducer.New(kafkaproducer.Dependencies{Brokers: brokers})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := producer.EnsureTopics(ctx); err != nil {
		t.Fatalf("ensure topics: %v", err)
	}
	support.RequireTopicPartitions(t, brokers, "posts", 2)

	clients := contracts.Clients{
		Content:   content.New(content.Dependencies{BaseURL: server.URL, APIKey: "test-key"}),
		Publisher: producer,
	}
	params := contracts.Parameters{OutboxBatchLimit: 10, OutboxClaimLease: time.Minute}
	result, err := outbox.OutboxRelay{}.Run(ctx, clients, params)
	if err != nil {
		t.Fatalf("relay run: %v", err)
	}
	if result.Claimed != 1 || result.Published != 1 || result.Failed != 0 {
		t.Fatalf("relay result = %+v, want claimed 1 published 1 failed 0", result)
	}
	if err := producer.Close(); err != nil {
		t.Fatalf("close producer: %v", err)
	}

	markPath, markedBy := stub.marked()
	if markPath != "/api/v1/outbox/evt-1/mark-published" {
		t.Fatalf("mark path = %q, want evt-1 mark-published", markPath)
	}
	if !strings.HasPrefix(markedBy, "scheduler-") || markedBy == "scheduler" {
		t.Fatalf("marked_by = %q, want per-run scheduler- identity", markedBy)
	}

	messages := support.ConsumeKeys(t, brokers, "posts", map[string]bool{"post-1": true})
	posted := messages["post-1"]
	if string(posted.Value) != `{"postId":"post-1","title":"T","body":"B"}` {
		t.Fatalf("consumed value = %q", posted.Value)
	}
	for key, want := range map[string]string{
		"outbox_id":    "evt-1",
		"event_type":   "post.created",
		"aggregate_id": "post-1",
		"seq":          "1",
	} {
		if got := headerValue(posted, key); got != want {
			t.Fatalf("header %s = %q, want %q", key, got, want)
		}
	}
}

func headerValue(msg kafka.Message, key string) string {
	for _, header := range msg.Headers {
		if header.Key == key {
			return string(header.Value)
		}
	}
	return ""
}
