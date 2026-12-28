package userinteractions_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers/contracts"
	userinteractionsconsumer "github.com/kunalPisolkar24/topos/services/workers/internal/consumers/userinteractions"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/clients"
	aiclient "github.com/kunalPisolkar24/topos/services/workers/internal/platform/clients/ai"
)

type fakeAI struct {
	err   error
	input aiclient.InteractionInput
	key   string
	calls int
}

var _ userinteractionsconsumer.AIClient = (*fakeAI)(nil)

func (f *fakeAI) RecordInteraction(_ context.Context, in aiclient.InteractionInput, key string) error {
	f.calls++
	f.input = in
	f.key = key
	return f.err
}

func typedErr(status int) error {
	return &clients.Error{Service: "test", StatusCode: status, Detail: "boom"}
}

func message(value string) contracts.Message {
	return contracts.Message{
		Topic:     "user-interacted",
		Partition: 1,
		Offset:    42,
		Key:       []byte("user-1"),
		Value:     []byte(value),
		Headers: map[string]string{
			"event_type":   "user.interacted",
			"outbox_id":    "evt-1",
			"aggregate_id": "user-1",
			"seq":          "1",
		},
	}
}

func newConsumer(ai *fakeAI) *userinteractionsconsumer.Consumer {
	return userinteractionsconsumer.New(userinteractionsconsumer.Dependencies{AI: ai})
}

func TestValidInteractionIsRecorded(t *testing.T) {
	ai := &fakeAI{}
	consumer := newConsumer(ai)
	if consumer.Name() != "user-interactions" {
		t.Fatalf("name = %q, want user-interactions", consumer.Name())
	}

	err := consumer.Handle(context.Background(), message(`{"userId":" user-1 ","postId":"post-1","kind":"like"}`))
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if ai.calls != 1 || ai.input.UserID != "user-1" || ai.input.PostID != "post-1" || ai.input.Kind != "like" {
		t.Fatalf("unexpected record call: %+v calls %d", ai.input, ai.calls)
	}
	if ai.key != "evt-1" {
		t.Fatalf("idempotency key = %q, want evt-1", ai.key)
	}
}

func TestAllKindsAreRecorded(t *testing.T) {
	for _, kind := range []string{"view", "like", "save"} {
		ai := &fakeAI{}
		payload := `{"userId":"user-1","postId":"post-1","kind":"` + kind + `"}`
		if err := newConsumer(ai).Handle(context.Background(), message(payload)); err != nil {
			t.Fatalf("kind %q: %v", kind, err)
		}
		if ai.calls != 1 || ai.input.Kind != kind {
			t.Fatalf("kind %q: unexpected record call: %+v calls %d", kind, ai.input, ai.calls)
		}
	}
}

func TestMissingOutboxIDFallsBackToTopicPartitionOffset(t *testing.T) {
	ai := &fakeAI{}
	msg := contracts.Message{
		Topic:     "user-interacted",
		Partition: 2,
		Offset:    5,
		Key:       []byte("user-1"),
		Value:     []byte(`{"userId":"user-1","postId":"post-1","kind":"view"}`),
	}

	if err := newConsumer(ai).Handle(context.Background(), msg); err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if ai.key != "user-interacted-2-5" {
		t.Fatalf("idempotency key = %q, want user-interacted-2-5", ai.key)
	}
}

func TestMalformedPayloadIsPermanent(t *testing.T) {
	ai := &fakeAI{}
	err := newConsumer(ai).Handle(context.Background(), message(`not-json`))
	if err == nil || !contracts.IsPermanent(err) {
		t.Fatalf("err = %v, want permanent", err)
	}
	if ai.calls != 0 {
		t.Fatalf("ai calls = %d, want 0", ai.calls)
	}
}

func TestEmptyPayloadIsPermanent(t *testing.T) {
	ai := &fakeAI{}
	msg := message("")
	err := newConsumer(ai).Handle(context.Background(), msg)
	if err == nil || !contracts.IsPermanent(err) {
		t.Fatalf("err = %v, want permanent", err)
	}
	if ai.calls != 0 {
		t.Fatalf("ai calls = %d, want 0", ai.calls)
	}
}

func TestBlankUserIDIsPermanent(t *testing.T) {
	ai := &fakeAI{}
	err := newConsumer(ai).Handle(context.Background(), message(`{"userId":"  ","postId":"post-1","kind":"view"}`))
	if err == nil || !contracts.IsPermanent(err) {
		t.Fatalf("err = %v, want permanent", err)
	}
	if ai.calls != 0 {
		t.Fatalf("ai calls = %d, want 0", ai.calls)
	}
}

func TestBlankPostIDIsPermanent(t *testing.T) {
	ai := &fakeAI{}
	err := newConsumer(ai).Handle(context.Background(), message(`{"userId":"user-1","postId":"","kind":"view"}`))
	if err == nil || !contracts.IsPermanent(err) {
		t.Fatalf("err = %v, want permanent", err)
	}
	if ai.calls != 0 {
		t.Fatalf("ai calls = %d, want 0", ai.calls)
	}
}

func TestUnknownKindIsPermanent(t *testing.T) {
	ai := &fakeAI{}
	err := newConsumer(ai).Handle(context.Background(), message(`{"userId":"user-1","postId":"post-1","kind":"share"}`))
	if err == nil || !contracts.IsPermanent(err) {
		t.Fatalf("err = %v, want permanent", err)
	}
	if ai.calls != 0 {
		t.Fatalf("ai calls = %d, want 0", ai.calls)
	}
}

func TestUnknownEventTypeIsPermanent(t *testing.T) {
	ai := &fakeAI{}
	msg := message(`{"userId":"user-1","postId":"post-1","kind":"view"}`)
	msg.Headers["event_type"] = "post.created"
	err := newConsumer(ai).Handle(context.Background(), msg)
	if err == nil || !contracts.IsPermanent(err) {
		t.Fatalf("err = %v, want permanent", err)
	}
	if ai.calls != 0 {
		t.Fatalf("ai calls = %d, want 0", ai.calls)
	}
}

func TestConflictIsTransient(t *testing.T) {
	ai := &fakeAI{err: typedErr(http.StatusConflict)}
	err := newConsumer(ai).Handle(context.Background(), message(`{"userId":"user-1","postId":"post-1","kind":"view"}`))
	if err == nil || contracts.IsPermanent(err) {
		t.Fatalf("err = %v, want transient on 409", err)
	}
}

func TestStoreUnavailableIsTransient(t *testing.T) {
	ai := &fakeAI{err: typedErr(http.StatusServiceUnavailable)}
	err := newConsumer(ai).Handle(context.Background(), message(`{"userId":"user-1","postId":"post-1","kind":"view"}`))
	if err == nil || contracts.IsPermanent(err) {
		t.Fatalf("err = %v, want transient on 503", err)
	}
}

func TestTransportErrorIsTransient(t *testing.T) {
	ai := &fakeAI{err: errors.New("dial boom")}
	err := newConsumer(ai).Handle(context.Background(), message(`{"userId":"user-1","postId":"post-1","kind":"view"}`))
	if err == nil || contracts.IsPermanent(err) {
		t.Fatalf("err = %v, want transient on transport error", err)
	}
}

func TestValidationIsPermanent(t *testing.T) {
	ai := &fakeAI{err: typedErr(http.StatusUnprocessableEntity)}
	err := newConsumer(ai).Handle(context.Background(), message(`{"userId":"user-1","postId":"post-1","kind":"view"}`))
	if err == nil || !contracts.IsPermanent(err) {
		t.Fatalf("err = %v, want permanent on 422", err)
	}
}

func TestUnauthorizedIsPermanent(t *testing.T) {
	ai := &fakeAI{err: typedErr(http.StatusUnauthorized)}
	err := newConsumer(ai).Handle(context.Background(), message(`{"userId":"user-1","postId":"post-1","kind":"view"}`))
	if err == nil || !contracts.IsPermanent(err) {
		t.Fatalf("err = %v, want permanent on 401", err)
	}
}
