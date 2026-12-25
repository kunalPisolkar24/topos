package services_test

import (
	"context"
	"errors"
	"go.uber.org/zap"
	"testing"
	"time"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/client"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/coalescer"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/decorator"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/store"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/db"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/content/internal/repository"
	svccache "github.com/kunalPisolkar24/topos/services/content/internal/services/cache"
	chatservice "github.com/kunalPisolkar24/topos/services/content/internal/services/chats"
	"github.com/kunalPisolkar24/topos/services/content/tests/integration/support"
)

func TestMongoOutageKeepsCachedReadsAndFailsWrites(t *testing.T) {
	if !support.DockerUp() {
		t.Skip("docker daemon unreachable; the container-backed layer needs it")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	fixture, err := support.NewMongo(ctx)
	if err != nil {
		t.Fatalf("start the mongo container: %v", err)
	}
	t.Cleanup(func() { fixture.Terminate(ctx) })

	dbClient, err := db.Connect(ctx, fixture.URI, testDatabase, db.PoolConfig{
		ConnectTimeout:         5 * time.Second,
		ServerSelectionTimeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatalf("db.Connect: %v", err)
	}
	t.Cleanup(func() { _ = dbClient.Disconnect(context.Background()) })

	repo, err := repository.New(ctx, dbClient.Database(), observability.NullTelemetry{})
	if err != nil {
		t.Fatalf("repository.New: %v", err)
	}
	cacheClient, err := client.New(support.Redis(t).Endpoint, client.PoolConfig{})
	if err != nil {
		t.Fatalf("client.New: %v", err)
	}
	if err := cacheClient.Ping(ctx); err != nil {
		t.Fatalf("client.Ping: %v", err)
	}
	t.Cleanup(func() { _ = cacheClient.Disconnect(context.Background()) })

	cached := svccache.NewCachedChats(svccache.CachedChatsDependencies{Repo: repo, Config: decorator.Config{Store: store.NewRedis(cacheClient.Raw()), Locker: lock.NewRedis(cacheClient.Raw()), Flights: coalescer.NewFlightGroup(), Policy: lock.NewPolicy(10 * time.Second), QueryTimeout: 3 * time.Second, Logger: zap.NewNop(), Telemetry: observability.NullTelemetry{}}})
	svc := chatservice.NewChatService(chatservice.ChatDependencies{Chats: cached})
	ownerID := owner()
	chat, err := svc.CreateChat(ctx, ownerID, "a question")
	if err != nil {
		t.Fatalf("CreateChat: %v", err)
	}
	if _, _, _, err := svc.GetChat(ctx, ownerID, chat.ID); err != nil {
		t.Fatalf("warm the chat cache: %v", err)
	}
	if _, err := svc.ListChats(ctx, ownerID, "", 10); err != nil {
		t.Fatalf("warm the list cache: %v", err)
	}

	fixture.Stop(t)

	got, messages, _, err := svc.GetChat(ctx, ownerID, chat.ID)
	if err != nil {
		t.Fatalf("GetChat over a dead mongo: %v", err)
	}
	if got.ID != chat.ID {
		t.Errorf("chat id = %q, want %q", got.ID, chat.ID)
	}
	if len(messages) != 1 {
		t.Errorf("messages = %+v, want the cached head page", messages)
	}
	if page, err := svc.ListChats(ctx, ownerID, "", 10); err != nil || len(page.Chats) != 1 {
		t.Errorf("ListChats = (%+v, %v), want the cached list", page, err)
	}

	_, err = svc.SaveUserMessage(ctx, chatservice.SaveUserMessageInput{OwnerID: ownerID, ChatID: chat.ID, MessageID: "message-2", Content: "another question", CreatedAt: time.Now().UTC()})
	if !errors.Is(err, models.ErrUnavailable) {
		t.Errorf("SaveUserMessage error = %v, want models.ErrUnavailable", err)
	}
}
