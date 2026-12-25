package processor_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"

	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers/contracts"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/processor"
)

type stubConsumer struct {
	failIDs map[string]bool
	seen    []string
}

func (s *stubConsumer) Name() string { return "stub" }
func (s *stubConsumer) Handle(_ context.Context, msg contracts.Message) error {
	s.seen = append(s.seen, msg.ID)
	if s.failIDs[msg.ID] {
		return errors.New("boom")
	}
	return nil
}

func TestProcessContinuesPastFailuresInOrder(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)
	consumer := &stubConsumer{failIDs: map[string]bool{"m2": true}}
	msgs := []contracts.Message{{ID: "m1"}, {ID: "m2"}, {ID: "m3"}}
	failed := processor.Process(context.Background(), consumer, msgs, time.Second, zap.New(core))
	if len(failed) != 1 || failed[0] != "m2" {
		t.Fatalf("failed = %v, want [m2]", failed)
	}
	if len(consumer.seen) != 3 || consumer.seen[0] != "m1" || consumer.seen[1] != "m2" || consumer.seen[2] != "m3" {
		t.Fatalf("order = %v, want sequential m1 m2 m3", consumer.seen)
	}
	entries := logs.FilterMessage("processor: message failed")
	if entries.Len() != 1 {
		t.Fatalf("message-failed records = %d, want one", entries.Len())
	}
	if got := entries.All()[0].ContextMap()["message_id"]; got != "m2" {
		t.Fatalf("message_id = %v, want m2", got)
	}
}

func TestProcessAllSucceed(t *testing.T) {
	consumer := &stubConsumer{}
	failed := processor.Process(context.Background(), consumer, []contracts.Message{{ID: "m1"}}, 0, nil)
	if len(failed) != 0 {
		t.Fatalf("failed = %v, want none", failed)
	}
}
