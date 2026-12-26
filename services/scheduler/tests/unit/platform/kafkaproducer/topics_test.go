package kafkaproducer_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/kafkaproducer"
)

func TestEnsureSuccessWithMismatchWarning(t *testing.T) {
	core, logs := observer.New(zapcore.WarnLevel)
	client := newTestClient(t, kafkaproducer.Dependencies{
		Brokers: []string{"localhost:9092"},
		Logger:  zap.New(core),
		CreateTopics: func(_ context.Context, configs []kafka.TopicConfig) (*kafka.CreateTopicsResponse, error) {
			if len(configs) != 2 || configs[0].Topic != "posts" || configs[0].NumPartitions != 2 ||
				configs[0].ReplicationFactor != -1 || len(configs[0].ConfigEntries) != 1 ||
				configs[0].ConfigEntries[0].ConfigName != "max.message.bytes" {
				t.Fatalf("unexpected topic configs: %+v", configs)
			}
			return &kafka.CreateTopicsResponse{Errors: map[string]error{
				"posts":           nil,
				"user-interacted": kafka.TopicAlreadyExists,
			}}, nil
		},
		TopicMetadata: func(_ context.Context, names []string) (*kafka.MetadataResponse, error) {
			if len(names) != 2 {
				t.Fatalf("unexpected metadata names: %v", names)
			}
			return &kafka.MetadataResponse{Topics: []kafka.Topic{
				{Name: "posts", Partitions: make([]kafka.Partition, 5)},
				{Name: "user-interacted", Partitions: make([]kafka.Partition, 4)},
			}}, nil
		},
	})
	defer func() { _ = client.Close() }()

	if err := client.EnsureTopics(context.Background()); err != nil {
		t.Fatal(err)
	}
	warnings := logs.FilterMessage("kafka: topic partition count differs from config")
	if warnings.Len() != 1 {
		t.Fatalf("mismatch warnings = %v, want 1", logs.All())
	}
	fields := warnings.All()[0].ContextMap()
	if fields["topic"] != "posts" || fields["actual"] != int64(5) || fields["desired"] != int64(2) {
		t.Fatalf("unexpected warning fields: %v", fields)
	}
}

func TestEnsureCreateCallError(t *testing.T) {
	client := newTestClient(t, kafkaproducer.Dependencies{
		Brokers: []string{"localhost:9092"},
		CreateTopics: func(context.Context, []kafka.TopicConfig) (*kafka.CreateTopicsResponse, error) {
			return nil, errors.New("dial refused")
		},
	})
	defer func() { _ = client.Close() }()

	err := client.EnsureTopics(context.Background())
	if err == nil || !strings.Contains(err.Error(), "dial refused") {
		t.Fatalf("expected wrapped create error, got %v", err)
	}
}

func TestEnsureTopicError(t *testing.T) {
	client := newTestClient(t, kafkaproducer.Dependencies{
		Brokers: []string{"localhost:9092"},
		CreateTopics: func(context.Context, []kafka.TopicConfig) (*kafka.CreateTopicsResponse, error) {
			return &kafka.CreateTopicsResponse{Errors: map[string]error{
				"posts": kafka.LeaderNotAvailable,
			}}, nil
		},
	})
	defer func() { _ = client.Close() }()

	err := client.EnsureTopics(context.Background())
	if err == nil || !strings.Contains(err.Error(), "posts") {
		t.Fatalf("expected per-topic error, got %v", err)
	}
}

func TestEnsureMetadataFailureIsNonFatal(t *testing.T) {
	core, logs := observer.New(zapcore.WarnLevel)
	client := newTestClient(t, kafkaproducer.Dependencies{
		Brokers: []string{"localhost:9092"},
		Logger:  zap.New(core),
		CreateTopics: func(context.Context, []kafka.TopicConfig) (*kafka.CreateTopicsResponse, error) {
			return &kafka.CreateTopicsResponse{Errors: map[string]error{}}, nil
		},
		TopicMetadata: func(context.Context, []string) (*kafka.MetadataResponse, error) {
			return nil, errors.New("metadata down")
		},
	})
	defer func() { _ = client.Close() }()

	if err := client.EnsureTopics(context.Background()); err != nil {
		t.Fatal(err)
	}
	if logs.FilterMessage("kafka: topic partition check failed").Len() != 1 {
		t.Fatalf("expected one metadata warning, got %v", logs.All())
	}
}
