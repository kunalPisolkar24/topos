package queue_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"

	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers/contracts"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/queue"
)

type fakeQueue struct {
	mu         sync.Mutex
	batches    [][]queue.Message
	receives   int
	deleted    []string
	receiveErr error
	deleteErr  error
}

func (f *fakeQueue) Receive(_ context.Context, _ int, _ time.Duration) ([]queue.Message, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.receives++
	if f.receiveErr != nil {
		err := f.receiveErr
		f.receiveErr = nil
		return nil, err
	}
	if len(f.batches) == 0 {
		return nil, nil
	}
	batch := f.batches[0]
	f.batches = f.batches[1:]
	return batch, nil
}

func (f *fakeQueue) DeleteBatch(_ context.Context, msgs []queue.Message) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.deleteErr != nil {
		return f.deleteErr
	}
	for _, msg := range msgs {
		f.deleted = append(f.deleted, msg.ID)
	}
	return nil
}

type stubConsumer struct{ failID string }

func captureLogs(t *testing.T) (*zap.Logger, *observer.ObservedLogs) {
	t.Helper()
	core, logs := observer.New(zapcore.DebugLevel)
	return zap.New(core), logs
}

func (s stubConsumer) Name() string { return "stub" }
func (s stubConsumer) Handle(_ context.Context, msg contracts.Message) error {
	if msg.ID == s.failID {
		return errors.New("boom")
	}
	return nil
}

func TestPollerDeletesOnlySuccesses(t *testing.T) {
	fq := &fakeQueue{batches: [][]queue.Message{{
		{ID: "m1", ReceiptHandle: "r1"},
		{ID: "m2", ReceiptHandle: "r2"},
		{ID: "m3", ReceiptHandle: "r3"},
	}}}
	logger, logs := captureLogs(t)
	poller := queue.NewPoller(queue.Dependencies{
		Queue:         fq,
		Consumer:      stubConsumer{failID: "m2"},
		BatchSize:     10,
		Wait:          time.Millisecond,
		Backoff:       time.Millisecond,
		IngestTimeout: time.Second,
		Telemetry:     observability.NullTelemetry{},
		Logger:        logger,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	poller.Run(ctx)

	fq.mu.Lock()
	defer fq.mu.Unlock()
	if len(fq.deleted) != 2 || fq.deleted[0] != "m1" || fq.deleted[1] != "m3" {
		t.Fatalf("deleted = %v, want [m1 m3] (failed m2 left for redelivery)", fq.deleted)
	}
	entries := logs.FilterMessage("batch completed")
	if entries.Len() != 1 {
		t.Fatalf("batch completed records = %d, want one: %v", entries.Len(), logs.All())
	}
	fields := entries.All()[0].ContextMap()
	for key, want := range map[string]string{
		"consumer": "stub", "status": "error", "messages": "3", "succeeded": "2", "failed": "1",
	} {
		if got := fmt.Sprint(fields[key]); got != want {
			t.Errorf("batch log field %q = %q, want %q (fields: %v)", key, got, want, fields)
		}
	}
	if fq.receives == 0 {
		t.Fatal("poller never received")
	}
}

func TestPollerStopsDuringBackoffOnCancel(t *testing.T) {
	fq := &fakeQueue{}
	fq.receiveErr = errors.New("elasticmq down")
	poller := queue.NewPoller(queue.Dependencies{
		Queue:         fq,
		Consumer:      stubConsumer{},
		BatchSize:     10,
		Wait:          time.Millisecond,
		Backoff:       30 * time.Second,
		IngestTimeout: time.Second,
		Telemetry:     observability.NullTelemetry{},
	})

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		poller.Run(ctx)
		close(done)
	}()
	time.Sleep(50 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("poller did not stop during backoff")
	}
}

func TestPollerSurvivesDeleteError(t *testing.T) {
	fq := &fakeQueue{
		batches:   [][]queue.Message{{{ID: "m1", ReceiptHandle: "r1"}}},
		deleteErr: errors.New("delete down"),
	}
	poller := queue.NewPoller(queue.Dependencies{
		Queue:         fq,
		Consumer:      stubConsumer{},
		BatchSize:     10,
		Wait:          time.Millisecond,
		Backoff:       time.Millisecond,
		IngestTimeout: time.Second,
		Telemetry:     observability.NullTelemetry{},
	})

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	poller.Run(ctx)

	fq.mu.Lock()
	defer fq.mu.Unlock()
	if fq.receives < 2 {
		t.Fatalf("receives = %d, want the loop to continue after a delete failure", fq.receives)
	}
}

func TestPollerSurvivesReceiveError(t *testing.T) {
	fq := &fakeQueue{receiveErr: errors.New("elasticmq down")}
	poller := queue.NewPoller(queue.Dependencies{
		Queue:         fq,
		Consumer:      stubConsumer{},
		BatchSize:     10,
		Wait:          time.Millisecond,
		Backoff:       time.Millisecond,
		IngestTimeout: time.Second,
		Telemetry:     observability.NullTelemetry{},
	})

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	poller.Run(ctx)

	fq.mu.Lock()
	defer fq.mu.Unlock()
	if fq.receives < 2 {
		t.Fatalf("receives = %d, want retries after error", fq.receives)
	}
}
