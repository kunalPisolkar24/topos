package utils_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/contracts"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/kafkaproducer/utils"
)

func TestWithTimeout(t *testing.T) {
	ctx, cancel := utils.WithTimeout(context.Background(), time.Hour)
	deadline, ok := ctx.Deadline()
	if !ok {
		t.Fatal("WithTimeout context must carry a deadline")
	}
	if remaining := time.Until(deadline); remaining <= 59*time.Minute || remaining > time.Hour {
		t.Fatalf("deadline is %v away, want about an hour", remaining)
	}
	cancel()
	if ctx.Err() != context.Canceled {
		t.Fatalf("after cancel err = %v, want context.Canceled", ctx.Err())
	}
}

func TestToKafkaMessage(t *testing.T) {
	got := utils.ToKafkaMessage(contracts.Message{
		Topic: "posts",
		Key:   []byte("post-1"),
		Value: []byte(`{"postId":"post-1"}`),
		Headers: []contracts.Header{
			{Key: "outbox_id", Value: []byte("evt-1")},
			{Key: "seq", Value: []byte("3")},
		},
	})
	if got.Topic != "posts" || string(got.Key) != "post-1" || string(got.Value) != `{"postId":"post-1"}` {
		t.Fatalf("message = %+v", got)
	}
	if got.Time.IsZero() {
		t.Fatal("message time must be set")
	}
	if len(got.Headers) != 2 || got.Headers[0].Key != "outbox_id" || string(got.Headers[0].Value) != "evt-1" ||
		got.Headers[1].Key != "seq" || string(got.Headers[1].Value) != "3" {
		t.Fatalf("message headers = %+v", got.Headers)
	}

	tombstone := utils.ToKafkaMessage(contracts.Message{Topic: "posts", Key: []byte("post-9")})
	if tombstone.Value != nil || len(tombstone.Headers) != 0 {
		t.Fatalf("tombstone = %+v, want nil value and no headers", tombstone)
	}
}

func TestPartitionCounts(t *testing.T) {
	counts := utils.PartitionCounts([]kafka.Topic{
		{Name: "posts", Partitions: make([]kafka.Partition, 5)},
		{Name: "user-interacted", Partitions: make([]kafka.Partition, 4)},
		{Name: "empty"},
	})
	if len(counts) != 3 || counts["posts"] != 5 || counts["user-interacted"] != 4 || counts["empty"] != 0 {
		t.Fatalf("PartitionCounts = %v, want map[posts:5 user-interacted:4 empty:0]", counts)
	}
}

func TestTopicCreationErrors(t *testing.T) {
	if err := utils.TopicCreationErrors(nil); err != nil {
		t.Fatalf("nil errors = %v, want nil", err)
	}
	ok := map[string]error{"posts": nil, "user-interacted": kafka.TopicAlreadyExists}
	if err := utils.TopicCreationErrors(ok); err != nil {
		t.Fatalf("nil and already-exists errors = %v, want nil", err)
	}

	sentinel := errors.New("not leader")
	err := utils.TopicCreationErrors(map[string]error{"posts": sentinel})
	if !errors.Is(err, sentinel) || err == nil || !strings.Contains(err.Error(), "kafka: create topic posts") {
		t.Fatalf("single topic error = %v, want wrapped sentinel for posts", err)
	}

	other := errors.New("unknown topic")
	err = utils.TopicCreationErrors(map[string]error{"posts": sentinel, "user-interacted": other})
	if !errors.Is(err, sentinel) || !errors.Is(err, other) ||
		!strings.Contains(err.Error(), "posts") || !strings.Contains(err.Error(), "user-interacted") {
		t.Fatalf("multiple topic errors = %v, want both wrapped", err)
	}
}
