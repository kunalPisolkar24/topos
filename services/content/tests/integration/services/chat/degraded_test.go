package services_test

import (
	"context"
	"go.uber.org/zap"
	"testing"
	"time"

	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/cache/client"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/cache/coalescer"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/cache/setup"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/db"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/observability"
	chatrepo "github.com/kunalPisolkar24/detectAI/services/chats/internal/repository/chat"
	chatservice "github.com/kunalPisolkar24/detectAI/services/chats/internal/services/chat"
	"github.com/kunalPisolkar24/detectAI/services/chats/tests/integration/support"
)

func TestBootDegradesToTheSourceWhenRedisIsUnreachable(t *testing.T) {
	ctx := testContext(t)
	service := newDegradedService(t)
	ownerID := owner()

	chat, err := service.CreateChat(ctx, ownerID, "a question")
	if err != nil {
		t.Fatalf("CreateChat: %v", err)
	}

	got, messages, _, err := service.GetChat(ctx, ownerID, chat.ID)
	if err != nil {
		t.Fatalf("GetChat: %v", err)
	}
	if got.ID != chat.ID {
		t.Errorf("chat id = %q, want %q", got.ID, chat.ID)
	}
	if len(messages) != 1 {
		t.Errorf("messages = %+v, want the first message from the source", messages)
	}

	page, err := service.ListChats(ctx, ownerID, "", 10)
	if err != nil {
		t.Fatalf("ListChats: %v", err)
	}
	if len(page.Chats) != 1 || page.Chats[0].ID != chat.ID {
		t.Errorf("chats = %+v, want the chat from the source", page.Chats)
	}
}

func newDegradedService(t *testing.T) *chatservice.ChatService {
	t.Helper()
	ctx := testContext(t)

	dbClient, err := db.Connect(ctx, support.Mongo(t).URI, testDatabase, db.PoolConfig{})
	if err != nil {
		t.Fatalf("db.Connect: %v", err)
	}
	t.Cleanup(func() { _ = dbClient.Disconnect(context.Background()) })

	repo, err := chatrepo.New(ctx, dbClient.Database(), observability.NullTelemetry{})
	if err != nil {
		t.Fatalf("chatrepo.New: %v", err)
	}

	plane, drain, err := setup.New(ctx, "redis://127.0.0.1:1", client.PoolConfig{}, zap.NewNop())
	if err != nil {
		t.Fatalf("setup.New: %v", err)
	}
	t.Cleanup(func() { _ = drain(context.Background()) })

	return chatservice.NewChatService(chatservice.Dependencies{Repo: repo, Cache: plane.Entries, Locker: plane.Locker, Flights: coalescer.NewFlightGroup(), Policy: lock.NewPolicy(10 * time.Second), Logger: zap.NewNop(), Telemetry: observability.NullTelemetry{}})
}
