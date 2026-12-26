//go:build integration

package support

import (
	"context"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/testcontainers/testcontainers-go/modules/redpanda"
)

func StartRedpanda(t *testing.T) []string {
	t.Helper()
	ctx := context.Background()
	container, err := redpanda.Run(ctx, "docker.redpanda.com/redpandadata/redpanda:v25.2.4")
	if err != nil {
		t.Fatalf("start redpanda: %v", err)
	}
	t.Cleanup(func() {
		if err := container.Terminate(context.Background()); err != nil {
			t.Errorf("terminate redpanda: %v", err)
		}
	})
	broker, err := container.KafkaSeedBroker(ctx)
	if err != nil {
		t.Fatalf("redpanda seed broker: %v", err)
	}
	return []string{broker}
}

func RequireTopicPartitions(t *testing.T, brokers []string, topic string, want int) {
	t.Helper()
	client := kafka.Client{Addr: kafka.TCP(brokers...), Timeout: 5 * time.Second}
	deadline := time.Now().Add(30 * time.Second)
	for {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		response, err := client.Metadata(ctx, &kafka.MetadataRequest{Addr: client.Addr, Topics: []string{topic}})
		cancel()
		count := -1
		if err == nil {
			for _, found := range response.Topics {
				if found.Name == topic {
					count = len(found.Partitions)
				}
			}
		}
		if count == want {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("topic %s partitions = %d (metadata err %v), want %d", topic, count, err, want)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func ConsumeKeys(t *testing.T, brokers []string, topic string, keys map[string]bool) map[string]kafka.Message {
	t.Helper()
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     brokers,
		Topic:       topic,
		GroupID:     "scheduler-integration-consumer",
		MinBytes:    1,
		MaxBytes:    1 << 20,
		StartOffset: kafka.FirstOffset,
	})
	defer func() { _ = reader.Close() }()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	found := make(map[string]kafka.Message, len(keys))
	for len(found) < len(keys) {
		msg, err := reader.ReadMessage(ctx)
		if err != nil {
			t.Fatalf("consume %s: %v after %d of %d messages", topic, err, len(found), len(keys))
		}
		if keys[string(msg.Key)] {
			found[string(msg.Key)] = msg
		}
	}
	return found
}
