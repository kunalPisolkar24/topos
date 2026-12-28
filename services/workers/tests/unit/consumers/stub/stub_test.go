package stub_test

import (
	"context"
	"testing"

	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers/contracts"
	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers/stub"
)

func TestStubConsumerAcksEverything(t *testing.T) {
	consumer := stub.NewStub(nil)
	if consumer.Name() != "stub" {
		t.Fatalf("name = %q, want stub", consumer.Name())
	}
	msg := contracts.Message{Topic: "posts", Partition: 1, Offset: 42, Key: []byte("post-1")}
	if err := consumer.Handle(context.Background(), msg); err != nil {
		t.Fatalf("tombstone handle: %v", err)
	}
	msg.Value = []byte(`{}`)
	if err := consumer.Handle(context.Background(), msg); err != nil {
		t.Fatalf("handle: %v", err)
	}
}
