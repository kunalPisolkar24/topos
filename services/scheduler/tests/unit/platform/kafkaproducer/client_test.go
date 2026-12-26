package kafkaproducer_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/contracts"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/kafkaproducer"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability"
)

type fakeWriter struct {
	messages []kafka.Message
	err      error
	closed   bool
}

func (f *fakeWriter) WriteMessages(_ context.Context, msgs ...kafka.Message) error {
	f.messages = append(f.messages, msgs...)
	return f.err
}

func (f *fakeWriter) Close() error {
	f.closed = true
	return nil
}

type fakeAdmin struct {
	calls  int
	topics []kafkaproducer.TopicSpec
	errs   []error
}

func (f *fakeAdmin) Ensure(_ context.Context, topics []kafkaproducer.TopicSpec) error {
	f.calls++
	f.topics = topics
	if len(f.errs) > 0 {
		err := f.errs[0]
		f.errs = f.errs[1:]
		return err
	}
	return nil
}

type fakeTelemetry struct {
	procedures []string
	codes      []observability.DownstreamCode
}

func (f *fakeTelemetry) TrackJob(ctx context.Context, _ string) (context.Context, func()) {
	return ctx, func() {}
}

func (f *fakeTelemetry) RecordJob(string, observability.JobStatus, time.Duration) {}

func (f *fakeTelemetry) RecordFailure(string, observability.FailureReason) {}

func (f *fakeTelemetry) RecordDownstream(procedure string, code observability.DownstreamCode, _ time.Duration) {
	f.procedures = append(f.procedures, procedure)
	f.codes = append(f.codes, code)
}

func (f *fakeTelemetry) Flush(context.Context) error    { return nil }
func (f *fakeTelemetry) Shutdown(context.Context) error { return nil }

func newTestClient(t *testing.T, deps kafkaproducer.Dependencies) *kafkaproducer.Client {
	t.Helper()
	client, err := kafkaproducer.New(deps)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

type fakeMechanism struct{}

func (fakeMechanism) Name() string { return "AWS" }

func (fakeMechanism) Start(context.Context) (sasl.StateMachine, []byte, error) {
	return fakeStateMachine{}, []byte("signed-token"), nil
}

type fakeStateMachine struct{}

func (fakeStateMachine) Next(context.Context, []byte) (bool, []byte, error) { return true, nil, nil }

func sampleMessage() contracts.Message {
	return contracts.Message{
		Topic: "posts",
		Key:   []byte("post-1"),
		Value: []byte(`{"postId":"post-1"}`),
		Headers: []contracts.Header{
			{Key: "outbox_id", Value: []byte("evt-1")},
			{Key: "seq", Value: []byte("3")},
		},
	}
}

func TestPublishTranslatesMessageAndEnsuresOnce(t *testing.T) {
	writer := &fakeWriter{}
	admin := &fakeAdmin{}
	telemetry := &fakeTelemetry{}
	client := newTestClient(t, kafkaproducer.Dependencies{
		Brokers:                  []string{"localhost:9092"},
		PostsPartitions:          2,
		UserInteractedPartitions: 4,
		Writer:                   writer,
		Admin:                    admin,
		Telemetry:                telemetry,
	})

	if err := client.Publish(context.Background(), sampleMessage()); err != nil {
		t.Fatal(err)
	}
	if err := client.Publish(context.Background(), sampleMessage()); err != nil {
		t.Fatal(err)
	}

	if admin.calls != 1 {
		t.Fatalf("ensure calls = %d, want 1", admin.calls)
	}
	if len(admin.topics) != 2 {
		t.Fatalf("ensure topics = %+v, want 2", admin.topics)
	}
	posts := admin.topics[0]
	if posts.Name != "posts" || posts.Partitions != 2 || posts.Config["max.message.bytes"] != "4194304" {
		t.Fatalf("unexpected posts spec: %+v", posts)
	}
	interacted := admin.topics[1]
	if interacted.Name != "user-interacted" || interacted.Partitions != 4 || interacted.Config["retention.ms"] != "259200000" {
		t.Fatalf("unexpected user-interacted spec: %+v", interacted)
	}

	if len(writer.messages) != 2 {
		t.Fatalf("written messages = %d, want 2", len(writer.messages))
	}
	msg := writer.messages[0]
	if msg.Topic != "posts" || string(msg.Key) != "post-1" || string(msg.Value) != `{"postId":"post-1"}` {
		t.Fatalf("unexpected kafka message: %+v", msg)
	}
	if msg.Time.IsZero() {
		t.Fatal("kafka message time must be set")
	}
	if len(msg.Headers) != 2 || msg.Headers[0].Key != "outbox_id" || string(msg.Headers[0].Value) != "evt-1" ||
		msg.Headers[1].Key != "seq" || string(msg.Headers[1].Value) != "3" {
		t.Fatalf("unexpected kafka headers: %+v", msg.Headers)
	}
	if len(telemetry.codes) != 2 || telemetry.codes[0] != observability.DownstreamOK {
		t.Fatalf("unexpected downstream telemetry: %v", telemetry.codes)
	}
}

func TestPublishDefaultsPartitionsAndTombstone(t *testing.T) {
	writer := &fakeWriter{}
	admin := &fakeAdmin{}
	client := newTestClient(t, kafkaproducer.Dependencies{
		Brokers: []string{"localhost:9092"},
		Writer:  writer,
		Admin:   admin,
	})

	if err := client.EnsureTopics(context.Background()); err != nil {
		t.Fatal(err)
	}
	if admin.topics[0].Partitions != 2 || admin.topics[1].Partitions != 4 {
		t.Fatalf("default partitions = %d/%d, want 2/4", admin.topics[0].Partitions, admin.topics[1].Partitions)
	}

	tombstone := contracts.Message{Topic: "posts", Key: []byte("post-9")}
	if err := client.Publish(context.Background(), tombstone); err != nil {
		t.Fatal(err)
	}
	if writer.messages[0].Value != nil {
		t.Fatalf("tombstone value = %q, want nil", writer.messages[0].Value)
	}
	if admin.calls != 1 {
		t.Fatalf("ensure calls = %d, want 1 (explicit EnsureTopics counts)", admin.calls)
	}
}

func TestEnsureFailureRetriesOnNextPublish(t *testing.T) {
	writer := &fakeWriter{}
	admin := &fakeAdmin{errs: []error{errors.New("broker down")}}
	client := newTestClient(t, kafkaproducer.Dependencies{
		Brokers: []string{"localhost:9092"},
		Writer:  writer,
		Admin:   admin,
	})

	if err := client.Publish(context.Background(), sampleMessage()); err == nil {
		t.Fatal("expected ensure failure")
	}
	if len(writer.messages) != 0 {
		t.Fatalf("writer must not be called when ensure fails, got %d", len(writer.messages))
	}
	if err := client.Publish(context.Background(), sampleMessage()); err != nil {
		t.Fatalf("second publish must retry ensure and succeed: %v", err)
	}
	if admin.calls != 2 {
		t.Fatalf("ensure calls = %d, want 2", admin.calls)
	}
}

func TestPublishWriterErrorPropagates(t *testing.T) {
	writer := &fakeWriter{err: errors.New("not leader")}
	telemetry := &fakeTelemetry{}
	client := newTestClient(t, kafkaproducer.Dependencies{
		Brokers:   []string{"localhost:9092"},
		Writer:    writer,
		Admin:     &fakeAdmin{},
		Telemetry: telemetry,
	})

	err := client.Publish(context.Background(), sampleMessage())
	if err == nil || !errors.Is(err, writer.err) {
		t.Fatalf("expected writer error, got %v", err)
	}
	if len(telemetry.codes) != 1 || telemetry.codes[0] != observability.DownstreamUnavailable {
		t.Fatalf("unexpected downstream telemetry: %v", telemetry.codes)
	}
}

func TestCloseDelegatesToWriter(t *testing.T) {
	writer := &fakeWriter{}
	client := newTestClient(t, kafkaproducer.Dependencies{
		Brokers: []string{"localhost:9092"},
		Writer:  writer,
		Admin:   &fakeAdmin{},
	})
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
	if !writer.closed {
		t.Fatal("writer.Close was not called")
	}
}

func TestNewIAMWithoutMechanismFails(t *testing.T) {
	client, err := kafkaproducer.New(kafkaproducer.Dependencies{
		Brokers: []string{"localhost:9092"},
		Auth:    kafkaproducer.AuthIAM,
	})
	if err == nil || client != nil {
		t.Fatalf("iam without mechanism must fail: client=%v err=%v", client, err)
	}
}

func TestNewUnsupportedAuthFails(t *testing.T) {
	if _, err := kafkaproducer.New(kafkaproducer.Dependencies{
		Brokers: []string{"localhost:9092"},
		Auth:    kafkaproducer.Auth("oauth"),
	}); err == nil {
		t.Fatal("unsupported auth mode must fail")
	}
}

func TestNewIAMWithMechanismPublishes(t *testing.T) {
	writer := &fakeWriter{}
	client := newTestClient(t, kafkaproducer.Dependencies{
		Brokers:       []string{"localhost:9092"},
		Auth:          kafkaproducer.AuthIAM,
		SASLMechanism: fakeMechanism{},
		Writer:        writer,
		Admin:         &fakeAdmin{},
	})
	defer func() { _ = client.Close() }()

	if err := client.Publish(context.Background(), sampleMessage()); err != nil {
		t.Fatal(err)
	}
	if len(writer.messages) != 1 {
		t.Fatalf("written messages = %d, want 1", len(writer.messages))
	}
}

func TestRealWriterUnreachableBrokerReturnsError(t *testing.T) {
	client := newTestClient(t, kafkaproducer.Dependencies{
		Brokers: []string{"127.0.0.1:1"},
		Admin:   &fakeAdmin{},
	})
	defer func() { _ = client.Close() }()

	if err := client.Publish(context.Background(), sampleMessage()); err == nil {
		t.Fatal("expected dial error from the real writer, not a panic or success")
	}
}

func TestRealAdminUnreachableBroker(t *testing.T) {
	client := newTestClient(t, kafkaproducer.Dependencies{
		Brokers: []string{"127.0.0.1:1"},
	})
	if err := client.EnsureTopics(context.Background()); err == nil {
		t.Fatal("expected ensure to fail against a closed port")
	}
	if err := client.Close(); err != nil {
		t.Fatalf("closing a lazily-dialed writer must succeed: %v", err)
	}
}
