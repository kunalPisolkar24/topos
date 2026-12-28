package kafka_test

import (
	"context"
	"encoding/base64"
	"errors"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"

	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers"
	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers/contracts"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/kafka"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/observability"
)

func esmRecord(topic string, partition, offset int64) events.KafkaRecord {
	return events.KafkaRecord{
		Topic:     topic,
		Partition: partition,
		Offset:    offset,
		Key:       base64.StdEncoding.EncodeToString([]byte("post-1")),
		Value:     base64.StdEncoding.EncodeToString([]byte(`{}`)),
		Headers: []map[string]events.JSONNumberBytes{
			{"outbox_id": []byte("evt-1")},
			{"event_type": []byte("post.created")},
		},
	}
}

func newESM(consumer contracts.Consumer, dlq kafka.DLQPublisher) *kafka.ESM {
	registry := consumers.NewRegistry([]consumers.Registration{
		{Topic: "posts", GroupID: "workers", Consumer: consumer},
	})
	return kafka.NewESM(kafka.ESMDependencies{
		Registry:       registry,
		DLQ:            dlq,
		ProcessTimeout: time.Second,
		Telemetry:      observability.NullTelemetry{},
	})
}

func TestESMAllSucceedNoFailures(t *testing.T) {
	consumer := &fakeConsumer{}
	event := events.KafkaEvent{Records: map[string][]events.KafkaRecord{
		"posts-0": {esmRecord("posts", 0, 10), esmRecord("posts", 0, 11)},
		"posts-1": {esmRecord("posts", 1, 20)},
	}}

	failures := newESM(consumer, &fakeDLQ{}).Handle(context.Background(), event)

	if len(failures) != 0 {
		t.Fatalf("failures = %+v, want none", failures)
	}
	if consumer.calls != 3 {
		t.Fatalf("calls = %d, want 3", consumer.calls)
	}
	first := consumer.seen[0]
	if string(first.Key) != "post-1" || string(first.Value) != `{}` {
		t.Fatalf("decoded key/value = %q/%q, want post-1/{}", first.Key, first.Value)
	}
	if first.Headers["outbox_id"] != "evt-1" || first.Headers["event_type"] != "post.created" {
		t.Fatalf("headers = %v, want outbox_id/event_type carried", first.Headers)
	}
}

func TestESMTransientStopsPartitionButNotOthers(t *testing.T) {
	consumer := &fakeConsumer{errs: []error{nil, errBoom}}
	event := events.KafkaEvent{Records: map[string][]events.KafkaRecord{
		"posts-0": {esmRecord("posts", 0, 10), esmRecord("posts", 0, 11), esmRecord("posts", 0, 12)},
		"posts-1": {esmRecord("posts", 1, 20)},
	}}

	failures := newESM(consumer, &fakeDLQ{}).Handle(context.Background(), event)

	if len(failures) != 1 || failures[0] != (kafka.Failure{Topic: "posts", Partition: 0, Offset: 11}) {
		t.Fatalf("failures = %+v, want posts/0@11 only", failures)
	}
	if consumer.calls != 3 {
		t.Fatalf("calls = %d, want 3 (offset 12 skipped, partition 1 processed)", consumer.calls)
	}
	if consumer.seen[2].Offset != 20 {
		t.Fatalf("third handled offset = %d, want 20", consumer.seen[2].Offset)
	}
}

func TestESMPermanentGoesToDLQAndContinues(t *testing.T) {
	consumer := &fakeConsumer{errs: []error{contracts.Permanent(errBoom)}}
	dlq := &fakeDLQ{}
	event := events.KafkaEvent{Records: map[string][]events.KafkaRecord{
		"posts-0": {esmRecord("posts", 0, 10), esmRecord("posts", 0, 11)},
	}}

	failures := newESM(consumer, dlq).Handle(context.Background(), event)

	if len(failures) != 0 || consumer.calls != 2 || dlq.calls != 1 {
		t.Fatalf("failures=%v calls=%d dlq=%d, want none/2/1", failures, consumer.calls, dlq.calls)
	}
}

func TestESMPermanentDLQFailureReportsFailure(t *testing.T) {
	consumer := &fakeConsumer{errs: []error{contracts.Permanent(errBoom)}}
	dlq := &fakeDLQ{err: errors.New("dlq down")}
	event := events.KafkaEvent{Records: map[string][]events.KafkaRecord{
		"posts-0": {esmRecord("posts", 0, 10), esmRecord("posts", 0, 11)},
	}}

	failures := newESM(consumer, dlq).Handle(context.Background(), event)

	if len(failures) != 1 || failures[0].Offset != 10 || consumer.calls != 1 {
		t.Fatalf("failures=%+v calls=%d, want failure@10 and no further partition records", failures, consumer.calls)
	}
}

func TestESMUnknownTopicFailsFirstPerPartition(t *testing.T) {
	consumer := &fakeConsumer{}
	event := events.KafkaEvent{Records: map[string][]events.KafkaRecord{
		"unknown-0": {esmRecord("unknown", 0, 5), esmRecord("unknown", 0, 6)},
		"unknown-1": {esmRecord("unknown", 1, 3)},
	}}

	failures := newESM(consumer, &fakeDLQ{}).Handle(context.Background(), event)

	want := []kafka.Failure{
		{Topic: "unknown", Partition: 0, Offset: 5},
		{Topic: "unknown", Partition: 1, Offset: 3},
	}
	if len(failures) != len(want) {
		t.Fatalf("failures = %+v, want %+v", failures, want)
	}
	for i := range want {
		if failures[i] != want[i] {
			t.Fatalf("failures[%d] = %+v, want %+v", i, failures[i], want[i])
		}
	}
	if consumer.calls != 0 {
		t.Fatalf("calls = %d, want 0 for unknown topic", consumer.calls)
	}
}

func TestESMEmptyEvent(t *testing.T) {
	failures := newESM(&fakeConsumer{}, &fakeDLQ{}).Handle(context.Background(), events.KafkaEvent{})
	if len(failures) != 0 {
		t.Fatalf("failures = %+v, want none", failures)
	}
}
