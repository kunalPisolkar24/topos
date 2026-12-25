package consumers_test

import (
	"context"
	"testing"

	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers"
	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers/contracts"
)

type fakeConsumer struct{ name string }

func (f fakeConsumer) Name() string { return f.name }
func (f fakeConsumer) Handle(context.Context, contracts.Message) error {
	return nil
}

func TestRegistryLookupByARN(t *testing.T) {
	payments := fakeConsumer{name: "payments"}
	registry := consumers.NewRegistry(map[string]contracts.Consumer{
		"arn:payments": payments,
		"":             fakeConsumer{name: "ignored"},
	})
	got, ok := registry.Lookup("arn:payments")
	if !ok || got.Name() != "payments" {
		t.Fatalf("Lookup(payments) = (%v, %v)", got, ok)
	}
	if _, ok := registry.Lookup("arn:unknown"); ok {
		t.Fatal("unknown ARN must not resolve")
	}
	if _, ok := registry.Lookup(""); ok {
		t.Fatal("empty ARN must not be registered")
	}
}
