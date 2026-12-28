package consumers_test

import (
	"context"
	"testing"

	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers"
	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers/contracts"
)

type fakeConsumer struct{ name string }

func (f fakeConsumer) Name() string { return f.name }

func (f fakeConsumer) Handle(context.Context, contracts.Message) error { return nil }

func TestRegistryLookupByTopic(t *testing.T) {
	consumer := fakeConsumer{name: "consumer-a"}
	registry := consumers.NewRegistry([]consumers.Registration{
		{Topic: "posts", GroupID: "workers", Consumer: consumer},
		{Topic: "", GroupID: "workers", Consumer: fakeConsumer{name: "ignored-topic"}},
		{Topic: "no-group", GroupID: "", Consumer: fakeConsumer{name: "ignored-group"}},
		{Topic: "no-consumer", GroupID: "workers", Consumer: nil},
	})
	got, ok := registry.Lookup("posts")
	if !ok || got.Name() != "consumer-a" {
		t.Fatalf("Lookup(posts) = (%v, %v)", got, ok)
	}
	if _, ok := registry.Lookup("unknown"); ok {
		t.Fatal("unknown topic must not resolve")
	}
	if registrations := registry.Registrations(); len(registrations) != 1 || registrations[0].Topic != "posts" {
		t.Fatalf("registrations = %+v, want only the valid posts entry", registrations)
	}
}

func TestRegistryRegistrationsReturnsCopy(t *testing.T) {
	registry := consumers.NewRegistry([]consumers.Registration{
		{Topic: "posts", GroupID: "workers", Consumer: fakeConsumer{name: "consumer-a"}},
	})
	registry.Registrations()[0].Topic = "mutated"
	if got, _ := registry.Lookup("posts"); got == nil {
		t.Fatal("mutating the returned slice must not affect the registry")
	}
}
