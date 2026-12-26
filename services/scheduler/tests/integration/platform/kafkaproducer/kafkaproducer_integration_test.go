//go:build integration

package kafkaproducer_test

import (
	"context"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/contracts"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/kafkaproducer"
	"github.com/kunalPisolkar24/topos/services/scheduler/tests/integration/support"
)

func TestEnsureTopicsCreatesRealTopics(t *testing.T) {
	brokers := support.StartRedpanda(t)
	client, err := kafkaproducer.New(kafkaproducer.Dependencies{Brokers: brokers})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := client.EnsureTopics(ctx); err != nil {
		t.Fatalf("ensure topics: %v", err)
	}
	support.RequireTopicPartitions(t, brokers, "posts", 2)
	support.RequireTopicPartitions(t, brokers, "user-interacted", 4)

	second, err := kafkaproducer.New(kafkaproducer.Dependencies{Brokers: brokers})
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	if err := second.EnsureTopics(ctx); err != nil {
		t.Fatalf("second ensure must tolerate existing topics: %v", err)
	}
}

func TestPublishRoundTripSurvivesClose(t *testing.T) {
	brokers := support.StartRedpanda(t)
	client, err := kafkaproducer.New(kafkaproducer.Dependencies{Brokers: brokers})
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := client.EnsureTopics(ctx); err != nil {
		t.Fatalf("ensure topics: %v", err)
	}
	support.RequireTopicPartitions(t, brokers, "posts", 2)

	err = client.Publish(ctx, contracts.Message{
		Topic: "posts",
		Key:   []byte("post-1"),
		Value: []byte(`{"postId":"post-1"}`),
		Headers: []contracts.Header{
			{Key: "outbox_id", Value: []byte("evt-1")},
			{Key: "seq", Value: []byte("3")},
		},
	})
	if err != nil {
		t.Fatalf("publish headed message: %v", err)
	}
	if err := client.Publish(ctx, contracts.Message{Topic: "posts", Key: []byte("post-9")}); err != nil {
		t.Fatalf("publish tombstone: %v", err)
	}
	if err := client.Close(); err != nil {
		t.Fatalf("close producer: %v", err)
	}

	messages := support.ConsumeKeys(t, brokers, "posts", map[string]bool{"post-1": true, "post-9": true})
	posted := messages["post-1"]
	if posted.Topic != "posts" || string(posted.Value) != `{"postId":"post-1"}` {
		t.Fatalf("round-tripped message = %+v", posted)
	}
	if got := headerValue(posted, "outbox_id"); got != "evt-1" {
		t.Fatalf("outbox_id header = %q, want evt-1", got)
	}
	if got := headerValue(posted, "seq"); got != "3" {
		t.Fatalf("seq header = %q, want 3", got)
	}
	if tombstone := messages["post-9"]; len(tombstone.Value) != 0 {
		t.Fatalf("tombstone value = %q, want empty", tombstone.Value)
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
