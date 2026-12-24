package services_test

import (
	"context"
	"errors"
	"go.uber.org/zap"
	"testing"

	chatmodels "github.com/kunalPisolkar24/detectAI/services/chats/internal/models/chat"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/cache/coalescer"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/observability"
	chatrepo "github.com/kunalPisolkar24/detectAI/services/chats/internal/repository/chat"
	chatservice "github.com/kunalPisolkar24/detectAI/services/chats/internal/services/chat"
	"github.com/kunalPisolkar24/detectAI/services/chats/tests/support"
)

func newRecordingService(repo *fakeRepository, entries *fakeCache) (*chatservice.ChatService, *testsupport.RecordingTelemetry) {
	recorder := &testsupport.RecordingTelemetry{}
	service := chatservice.NewChatService(chatservice.Dependencies{Repo: repo, Cache: entries, Locker: lock.Null{}, Flights: coalescer.NewFlightGroup(), Policy: testPolicy(), Logger: zap.NewNop(), Telemetry: recorder})
	return service, recorder
}

func readingRepo() *fakeRepository {
	return &fakeRepository{
		chat: func(_ context.Context, ownerID, chatID string) (chatmodels.Chat, error) {
			return chatmodels.Chat{ID: chatID, UserID: ownerID, Title: "a title"}, nil
		},
		chatHistory: func(_ context.Context, in chatrepo.ChatHistoryInput) ([]chatmodels.Message, string, error) {
			return []chatmodels.Message{{ID: "m1", ChatID: in.ChatID}}, "", nil
		},
	}
}

func TestTheServiceRecordsEveryCacheOperationItMakes(t *testing.T) {
	service, recorder := newRecordingService(readingRepo(), newFakeCache())

	for range 2 {
		if _, _, _, err := service.GetChat(context.Background(), "owner-1", "chat-1"); err != nil {
			t.Fatalf("GetChat: %v", err)
		}
	}

	// A cold fill reads the cache twice: once before the lock and once inside
	// it, so the winner never repeats a fill another caller already finished.
	// Each of those misses also consults the negative marker.
	want := []testsupport.CacheOperation{
		{Operation: observability.CacheOperationChat, Result: observability.CacheMiss},
		{Operation: observability.CacheOperationNegative, Result: observability.CacheMiss},
		{Operation: observability.CacheOperationChat, Result: observability.CacheMiss},
		{Operation: observability.CacheOperationNegative, Result: observability.CacheMiss},
		{Operation: observability.CacheOperationPutChat, Result: observability.CacheOK},
		{Operation: observability.CacheOperationHead, Result: observability.CacheMiss},
		{Operation: observability.CacheOperationHead, Result: observability.CacheMiss},
		{Operation: observability.CacheOperationPutHead, Result: observability.CacheOK},
		{Operation: observability.CacheOperationChat, Result: observability.CacheHit},
		{Operation: observability.CacheOperationHead, Result: observability.CacheHit},
	}
	got := recorder.CacheOperations()
	if len(got) != len(want) {
		t.Fatalf("cache operations = %v, want %v", got, want)
	}
	for index, expected := range want {
		if got[index].Operation != expected.Operation || got[index].Result != expected.Result {
			t.Errorf("cache operation %d = %s/%s, want %s/%s", index,
				got[index].Operation, got[index].Result, expected.Operation, expected.Result)
		}
	}
}

func TestTheServiceRecordsAnAbsorbedCacheFault(t *testing.T) {
	entries := newFakeCache()
	entries.readErr = errors.New("redis is down")
	service, recorder := newRecordingService(readingRepo(), entries)

	if _, _, _, err := service.GetChat(context.Background(), "owner-1", "chat-1"); err != nil {
		t.Fatalf("GetChat: %v", err)
	}

	want := []testsupport.CacheOperation{
		{Operation: observability.CacheOperationChat, Result: observability.CacheError},
		{Operation: observability.CacheOperationChat, Result: observability.CacheError},
		{Operation: observability.CacheOperationPutChat, Result: observability.CacheOK},
		{Operation: observability.CacheOperationHead, Result: observability.CacheError},
		{Operation: observability.CacheOperationHead, Result: observability.CacheError},
		{Operation: observability.CacheOperationPutHead, Result: observability.CacheOK},
	}
	got := recorder.CacheOperations()
	if len(got) != len(want) {
		t.Fatalf("cache operations = %v, want %v", got, want)
	}
	for index, expected := range want {
		if got[index].Operation != expected.Operation || got[index].Result != expected.Result {
			t.Errorf("cache operation %d = %s/%s, want %s/%s", index,
				got[index].Operation, got[index].Result, expected.Operation, expected.Result)
		}
	}
}

func TestTheServiceRecordsTheRejectedField(t *testing.T) {
	service, recorder := newRecordingService(&fakeRepository{}, newFakeCache())

	if _, err := service.CreateChat(context.Background(), "owner-1", "   "); err == nil {
		t.Fatal("CreateChat = nil error, want a validation failure")
	}

	if rejections := recorder.ValidationRejections(); len(rejections) != 1 || rejections[0] != "content" {
		t.Errorf("rejected fields = %v, want [content]", rejections)
	}
}
