package kafka_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	kafkaGo "github.com/segmentio/kafka-go"

	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/kafka"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/observability"
)

type fakeWriter struct {
	msgs   []kafkaGo.Message
	err    error
	closed bool
}

func (w *fakeWriter) WriteMessages(_ context.Context, msgs ...kafkaGo.Message) error {
	w.msgs = append(w.msgs, msgs...)
	return w.err
}

func (w *fakeWriter) Close() error {
	w.closed = true
	return nil
}

func TestDLQPublishPreservesMessageAndHeaders(t *testing.T) {
	writer := &fakeWriter{}
	dlq := kafka.NewDLQWriter(kafka.DLQDependencies{
		Topic:     "posts-dlq",
		Writer:    writer,
		Telemetry: observability.NullTelemetry{},
	})
	msg := kafka.Message{
		Topic: "posts", Partition: 2, Offset: 77,
		Key:   []byte("post-9"),
		Value: []byte(`{"title":"x"}`),
		Headers: map[string]string{
			"outbox_id":  "evt-9",
			"event_type": "post.created",
		},
	}
	if err := dlq.Publish(context.Background(), msg, errors.New("boom")); err != nil {
		t.Fatal(err)
	}
	if len(writer.msgs) != 1 {
		t.Fatalf("written = %d, want 1", len(writer.msgs))
	}
	out := writer.msgs[0]
	if out.Topic != "posts-dlq" || string(out.Key) != "post-9" || string(out.Value) != `{"title":"x"}` {
		t.Fatalf("written message = %+v", out)
	}
	headers := map[string]string{}
	for _, header := range out.Headers {
		headers[header.Key] = string(header.Value)
	}
	want := map[string]string{
		"outbox_id":        "evt-9",
		"event_type":       "post.created",
		"error":            "boom",
		"origin_topic":     "posts",
		"origin_partition": "2",
		"origin_offset":    "77",
	}
	for key, wantValue := range want {
		if headers[key] != wantValue {
			t.Fatalf("header %q = %q, want %q (all: %v)", key, headers[key], wantValue, headers)
		}
	}
	if err := dlq.Close(); err != nil || !writer.closed {
		t.Fatalf("close = %v, closed = %v", err, writer.closed)
	}
}

func TestDLQPublishTruncatesLongError(t *testing.T) {
	writer := &fakeWriter{}
	dlq := kafka.NewDLQWriter(kafka.DLQDependencies{Topic: "posts-dlq", Writer: writer})
	cause := errors.New(strings.Repeat("é", 600))
	if err := dlq.Publish(context.Background(), testMessage(), cause); err != nil {
		t.Fatal(err)
	}
	for _, header := range writer.msgs[0].Headers {
		if header.Key == kafka.HeaderError && len([]rune(string(header.Value))) != 512 {
			t.Fatalf("error header runes = %d, want 512", len([]rune(string(header.Value))))
		}
	}
}

func TestDLQPublishWriterError(t *testing.T) {
	writer := &fakeWriter{err: errors.New("broker down")}
	dlq := kafka.NewDLQWriter(kafka.DLQDependencies{
		Topic:     "posts-dlq",
		Writer:    writer,
		Telemetry: observability.NullTelemetry{},
	})
	if err := dlq.Publish(context.Background(), testMessage(), errBoom); err == nil {
		t.Fatal("writer failure must propagate")
	}
}

func TestDLQWriterDefaultsToRealWriter(t *testing.T) {
	dlq := kafka.NewDLQWriter(kafka.DLQDependencies{Brokers: []string{"localhost:9092"}, Topic: "posts-dlq"})
	if dlq == nil {
		t.Fatal("default writer must be constructed")
	}
	if err := dlq.Close(); err != nil {
		t.Fatalf("close unused writer: %v", err)
	}
}
