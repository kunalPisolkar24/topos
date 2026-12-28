package kafka_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers/contracts"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/kafka"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/observability"
)

type fakeFetcher struct {
	msgs      []kafka.Message
	fetchErrs []error
	committed []kafka.Message
	commitErr error
}

func (f *fakeFetcher) Fetch(ctx context.Context) (kafka.Message, error) {
	if len(f.fetchErrs) > 0 {
		err := f.fetchErrs[0]
		f.fetchErrs = f.fetchErrs[1:]
		return kafka.Message{}, err
	}
	if len(f.msgs) == 0 {
		<-ctx.Done()
		return kafka.Message{}, ctx.Err()
	}
	msg := f.msgs[0]
	f.msgs = f.msgs[1:]
	return msg, nil
}

func (f *fakeFetcher) Commit(_ context.Context, msg kafka.Message) error {
	f.committed = append(f.committed, msg)
	return f.commitErr
}

func (f *fakeFetcher) Close() error { return nil }

type fakeConsumer struct {
	calls    int
	errs     []error
	seen     []contracts.Message
	onHandle func()
}

func (c *fakeConsumer) Name() string { return "fake" }

func (c *fakeConsumer) Handle(_ context.Context, msg contracts.Message) error {
	c.calls++
	c.seen = append(c.seen, msg)
	var err error
	if len(c.errs) > 0 {
		err = c.errs[0]
		c.errs = c.errs[1:]
	}
	if c.onHandle != nil {
		c.onHandle()
	}
	return err
}

type fakeDLQ struct {
	calls  int
	err    error
	msgs   []kafka.Message
	causes []error
}

func (d *fakeDLQ) Publish(_ context.Context, msg kafka.Message, cause error) error {
	d.calls++
	d.msgs = append(d.msgs, msg)
	d.causes = append(d.causes, cause)
	return d.err
}

func (d *fakeDLQ) Close() error { return nil }

var errBoom = errors.New("boom")

func testMessage() kafka.Message {
	return kafka.Message{
		Topic: "posts", Partition: 1, Offset: 9,
		Key: []byte("post-1"), Value: []byte(`{}`),
		Headers: map[string]string{"outbox_id": "evt-1"},
	}
}

func newRunner(fetcher kafka.Fetcher, consumer contracts.Consumer, dlq kafka.DLQPublisher) *kafka.Runner {
	return kafka.NewRunner(kafka.RunnerDependencies{
		Fetcher:        fetcher,
		Consumer:       consumer,
		DLQ:            dlq,
		MaxAttempts:    3,
		Backoff:        time.Millisecond,
		ProcessTimeout: time.Second,
		Telemetry:      observability.NullTelemetry{},
	})
}

func TestRunnerCommitsOnSuccess(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	fetcher := &fakeFetcher{msgs: []kafka.Message{testMessage()}}
	consumer := &fakeConsumer{onHandle: cancel}
	dlq := &fakeDLQ{}

	newRunner(fetcher, consumer, dlq).Run(ctx)

	if consumer.calls != 1 || len(fetcher.committed) != 1 || dlq.calls != 0 {
		t.Fatalf("calls=%d committed=%d dlq=%d, want 1/1/0", consumer.calls, len(fetcher.committed), dlq.calls)
	}
	if fetcher.committed[0].Offset != 9 {
		t.Fatalf("committed offset = %d, want 9", fetcher.committed[0].Offset)
	}
}

func TestRunnerRetriesTransientThenCommits(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	fetcher := &fakeFetcher{msgs: []kafka.Message{testMessage()}}
	consumer := &fakeConsumer{errs: []error{errBoom, errBoom}}
	consumer.onHandle = func() {
		if consumer.calls == 3 {
			cancel()
		}
	}
	dlq := &fakeDLQ{}

	newRunner(fetcher, consumer, dlq).Run(ctx)

	if consumer.calls != 3 || len(fetcher.committed) != 1 || dlq.calls != 0 {
		t.Fatalf("calls=%d committed=%d dlq=%d, want 3/1/0", consumer.calls, len(fetcher.committed), dlq.calls)
	}
}

func TestRunnerPermanentGoesStraightToDLQ(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	fetcher := &fakeFetcher{msgs: []kafka.Message{testMessage()}}
	consumer := &fakeConsumer{errs: []error{contracts.Permanent(errBoom)}, onHandle: cancel}
	dlq := &fakeDLQ{}

	newRunner(fetcher, consumer, dlq).Run(ctx)

	if consumer.calls != 1 || len(fetcher.committed) != 1 || dlq.calls != 1 {
		t.Fatalf("calls=%d committed=%d dlq=%d, want 1/1/1", consumer.calls, len(fetcher.committed), dlq.calls)
	}
	if !errors.Is(dlq.causes[0], errBoom) {
		t.Fatalf("dlq cause = %v, want boom", dlq.causes[0])
	}
}

func TestRunnerExhaustedTransientGoesToDLQ(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	fetcher := &fakeFetcher{msgs: []kafka.Message{testMessage()}}
	consumer := &fakeConsumer{errs: []error{errBoom, errBoom, errBoom}}
	consumer.onHandle = func() {
		if consumer.calls == 3 {
			cancel()
		}
	}
	dlq := &fakeDLQ{}

	newRunner(fetcher, consumer, dlq).Run(ctx)

	if consumer.calls != 3 || len(fetcher.committed) != 1 || dlq.calls != 1 {
		t.Fatalf("calls=%d committed=%d dlq=%d, want 3/1/1", consumer.calls, len(fetcher.committed), dlq.calls)
	}
}

func TestRunnerStopsWithoutCommitWhenDLQFails(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	fetcher := &fakeFetcher{msgs: []kafka.Message{testMessage()}, fetchErrs: nil}
	consumer := &fakeConsumer{errs: []error{contracts.Permanent(errBoom)}}
	dlq := &fakeDLQ{err: errors.New("dlq down")}

	newRunner(fetcher, consumer, dlq).Run(ctx)

	if len(fetcher.committed) != 0 {
		t.Fatalf("committed = %d, want 0 when DLQ publish fails", len(fetcher.committed))
	}
}

func TestRunnerFetchErrorBackoffThenSuccess(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	fetcher := &fakeFetcher{msgs: []kafka.Message{testMessage()}, fetchErrs: []error{errBoom}}
	consumer := &fakeConsumer{onHandle: cancel}
	dlq := &fakeDLQ{}

	newRunner(fetcher, consumer, dlq).Run(ctx)

	if consumer.calls != 1 || len(fetcher.committed) != 1 {
		t.Fatalf("calls=%d committed=%d, want 1/1", consumer.calls, len(fetcher.committed))
	}
}

func TestRunnerCommitFailureIsLoggedAndRunContinues(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	fetcher := &fakeFetcher{msgs: []kafka.Message{testMessage()}, commitErr: errBoom}
	consumer := &fakeConsumer{onHandle: cancel}
	dlq := &fakeDLQ{}

	newRunner(fetcher, consumer, dlq).Run(ctx)

	if consumer.calls != 1 || len(fetcher.committed) != 1 {
		t.Fatalf("calls=%d committed=%d, want 1/1 attempted", consumer.calls, len(fetcher.committed))
	}
}

func TestRunnerDefaultsNilTelemetryLoggerAndAttempts(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	fetcher := &fakeFetcher{msgs: []kafka.Message{testMessage()}, fetchErrs: []error{errBoom}}
	consumer := &fakeConsumer{onHandle: cancel}
	runner := kafka.NewRunner(kafka.RunnerDependencies{
		Fetcher:  fetcher,
		Consumer: consumer,
	})

	runner.Run(ctx)

	if consumer.calls != 1 || len(fetcher.committed) != 1 {
		t.Fatalf("calls=%d committed=%d, want 1/1 with zero-value deps", consumer.calls, len(fetcher.committed))
	}
}

func TestRunnerStopsWithoutCommitWhenDLQNotConfigured(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	fetcher := &fakeFetcher{msgs: []kafka.Message{testMessage()}}
	consumer := &fakeConsumer{errs: []error{contracts.Permanent(errBoom)}}

	newRunner(fetcher, consumer, nil).Run(ctx)

	if len(fetcher.committed) != 0 {
		t.Fatalf("committed = %d, want 0 without a DLQ publisher", len(fetcher.committed))
	}
}
