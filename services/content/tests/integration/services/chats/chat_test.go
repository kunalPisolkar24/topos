package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	driver "github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	chatmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/chats"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/client"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/coalescer"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/decorator"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/keys"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/store"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/db"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/content/internal/repository"
	svccache "github.com/kunalPisolkar24/topos/services/content/internal/services/cache"
	chatservice "github.com/kunalPisolkar24/topos/services/content/internal/services/chats"
	"github.com/kunalPisolkar24/topos/services/content/tests/integration/support"
)

const testDatabase = "content_db_test"

func TestMain(m *testing.M) {
	support.Main(m)
}

type stack struct {
	service chatservice.ChatService
	redis   *driver.Client
}

func TestCreateChatPersistsTheFirstMessage(t *testing.T) {
	service := newStack(t).service
	owner := owner()
	ctx := testContext(t)

	chat, err := service.CreateChat(ctx, owner, "who wrote the retry logic")
	if err != nil {
		t.Fatalf("CreateChat: %v", err)
	}
	if chat.Title != "who wrote the retry logic" {
		t.Errorf("title = %q, want the derived first message", chat.Title)
	}

	messages, _, err := service.GetChatHistory(ctx, chatservice.GetChatHistoryInput{OwnerID: owner, ChatID: chat.ID, Cursor: "", Limit: 10})
	if err != nil {
		t.Fatalf("GetChatHistory: %v", err)
	}
	if len(messages) != 1 {
		t.Fatalf("messages = %d, want the first message", len(messages))
	}
	if messages[0].Content != "who wrote the retry logic" {
		t.Errorf("content = %q, want the initial message", messages[0].Content)
	}
	if messages[0].Role != chatmodels.RoleUser {
		t.Errorf("role = %q, want the user role", messages[0].Role)
	}
}

func TestAReadPopulatesTheCache(t *testing.T) {
	stack := newStack(t)
	owner := owner()
	ctx := testContext(t)

	chat, err := stack.service.CreateChat(ctx, owner, "a question")
	if err != nil {
		t.Fatalf("CreateChat: %v", err)
	}
	if _, _, _, err := stack.service.GetChat(ctx, owner, chat.ID); err != nil {
		t.Fatalf("GetChat: %v", err)
	}
	if _, err := stack.service.ListChats(ctx, owner, "", 0); err != nil {
		t.Fatalf("ListChats: %v", err)
	}

	for _, key := range []string{
		keys.DataKey(keys.ChatResource(chat.ID)),
		keys.DataKey(keys.ChatHeadResource(chat.ID)),
		keys.DataKey(keys.OwnerChatsResource(owner)),
	} {
		if exists := stack.redis.Exists(ctx, key).Val(); exists == 0 {
			t.Errorf("key %s is missing, want the read to populate it", key)
		}
	}
}

func TestListChatsPagesThroughCursors(t *testing.T) {
	stack := newStack(t)
	owner := owner()
	ctx := testContext(t)

	var created []string
	for _, title := range []string{"one", "two", "three", "four", "five"} {
		chat, err := stack.service.CreateChat(ctx, owner, title)
		if err != nil {
			t.Fatalf("CreateChat %q: %v", title, err)
		}
		created = append(created, chat.ID)
		time.Sleep(2 * time.Millisecond)
	}

	var got []string
	cursor := ""
	pages := 0
	for {
		page, err := stack.service.ListChats(ctx, owner, cursor, 2)
		if err != nil {
			t.Fatalf("ListChats page %d: %v", pages+1, err)
		}
		pages++
		for _, summary := range page.Chats {
			got = append(got, summary.ID)
		}
		cursor = page.NextCursor
		if cursor == "" {
			break
		}
		if pages > 10 {
			t.Fatal("paging did not terminate")
		}
	}

	if pages != 3 {
		t.Errorf("pages = %d, want 3", pages)
	}
	want := make([]string, 0, len(created))
	for i := len(created) - 1; i >= 0; i-- {
		want = append(want, created[i])
	}
	if len(got) != len(want) {
		t.Fatalf("paged chats = %v, want %v", got, want)
	}
	for i, id := range want {
		if got[i] != id {
			t.Errorf("chat %d = %q, want %q", i, got[i], id)
		}
	}
}

func TestARenameInvalidatesTheCachedChat(t *testing.T) {
	stack := newStack(t)
	owner := owner()
	ctx := testContext(t)

	chat, err := stack.service.CreateChat(ctx, owner, "before")
	if err != nil {
		t.Fatalf("CreateChat: %v", err)
	}
	if _, _, _, err := stack.service.GetChat(ctx, owner, chat.ID); err != nil {
		t.Fatalf("GetChat: %v", err)
	}

	summary, err := stack.service.RenameChat(ctx, owner, chat.ID, "after")
	if err != nil {
		t.Fatalf("RenameChat: %v", err)
	}
	if summary.Title != "after" {
		t.Errorf("title = %q, want %q", summary.Title, "after")
	}
	if exists := stack.redis.Exists(ctx, keys.DataKey(keys.ChatResource(chat.ID))).Val(); exists != 0 {
		t.Error("the cached chat survived the rename, want it invalidated")
	}
}

func TestAnAppendInvalidatesTheCachedHead(t *testing.T) {
	stack := newStack(t)
	owner := owner()
	ctx := testContext(t)

	chat, err := stack.service.CreateChat(ctx, owner, "first")
	if err != nil {
		t.Fatalf("CreateChat: %v", err)
	}
	if _, _, _, err := stack.service.GetChat(ctx, owner, chat.ID); err != nil {
		t.Fatalf("GetChat: %v", err)
	}

	if _, err := stack.service.SaveUserMessage(ctx, chatservice.SaveUserMessageInput{OwnerID: owner, ChatID: chat.ID, MessageID: uuid.NewString(), Content: "second", CreatedAt: time.Now().UTC()}); err != nil {
		t.Fatalf("SaveUserMessage: %v", err)
	}
	if exists := stack.redis.Exists(ctx, keys.DataKey(keys.ChatHeadResource(chat.ID))).Val(); exists != 0 {
		t.Error("the cached head survived the append, want it invalidated")
	}
}

func TestACreateInvalidatesTheOwnerList(t *testing.T) {
	stack := newStack(t)
	owner := owner()
	ctx := testContext(t)

	if _, err := stack.service.ListChats(ctx, owner, "", 0); err != nil {
		t.Fatalf("ListChats: %v", err)
	}
	if exists := stack.redis.Exists(ctx, keys.DataKey(keys.OwnerChatsResource(owner))).Val(); exists == 0 {
		t.Fatal("the sidebar list is missing, want the read to populate it")
	}

	if _, err := stack.service.CreateChat(ctx, owner, "a new chat"); err != nil {
		t.Fatalf("CreateChat: %v", err)
	}
	if exists := stack.redis.Exists(ctx, keys.DataKey(keys.OwnerChatsResource(owner))).Val(); exists != 0 {
		t.Error("the cached sidebar survived the create, want it invalidated")
	}
}

func TestADeleteInvalidatesTheChat(t *testing.T) {
	stack := newStack(t)
	owner := owner()
	ctx := testContext(t)

	chat, err := stack.service.CreateChat(ctx, owner, "doomed")
	if err != nil {
		t.Fatalf("CreateChat: %v", err)
	}
	if _, _, _, err := stack.service.GetChat(ctx, owner, chat.ID); err != nil {
		t.Fatalf("GetChat: %v", err)
	}

	if err := stack.service.DeleteChat(ctx, owner, chat.ID); err != nil {
		t.Fatalf("DeleteChat: %v", err)
	}
	for _, key := range []string{keys.DataKey(keys.ChatResource(chat.ID)), keys.DataKey(keys.ChatHeadResource(chat.ID))} {
		if exists := stack.redis.Exists(ctx, key).Val(); exists != 0 {
			t.Errorf("key %s survived the delete, want it invalidated", key)
		}
	}
}

func TestACachedChatStillEnforcesOwnership(t *testing.T) {
	stack := newStack(t)
	ownerID := owner()
	ctx := testContext(t)

	chat, err := stack.service.CreateChat(ctx, ownerID, "private")
	if err != nil {
		t.Fatalf("CreateChat: %v", err)
	}
	if _, _, _, err := stack.service.GetChat(ctx, ownerID, chat.ID); err != nil {
		t.Fatalf("GetChat: %v", err)
	}

	if _, _, _, err := stack.service.GetChat(ctx, owner(), chat.ID); !errors.Is(err, models.ErrNotFound) {
		t.Errorf("err = %v, want %v for another owner reading a cached chat", err, models.ErrNotFound)
	}
}

func TestARedisOutageDegradesToTheSource(t *testing.T) {
	if !support.DockerUp() {
		t.Skip("docker daemon unreachable; the container-backed layer needs it")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	fixture, err := support.NewRedis(ctx)
	if err != nil {
		t.Fatalf("start the redis container: %v", err)
	}
	t.Cleanup(func() { fixture.Terminate(ctx) })

	core, logs := observer.New(zapcore.WarnLevel)
	logger := zap.New(core)
	stack := newStackWith(t, fixture.Endpoint, logger)
	owner := owner()

	chat, err := stack.service.CreateChat(ctx, owner, "a question")
	if err != nil {
		t.Fatalf("CreateChat: %v", err)
	}
	fixture.Stop(t)

	read, _, _, err := stack.service.GetChat(ctx, owner, chat.ID)
	if err != nil {
		t.Fatalf("GetChat over a dead redis: %v", err)
	}
	if read.ID != chat.ID {
		t.Errorf("chat id = %q, want %q", read.ID, chat.ID)
	}
	if _, err := stack.service.CreateChat(ctx, owner, "another question"); err != nil {
		t.Fatalf("CreateChat over a dead redis: %v", err)
	}
	if logs.FilterMessage("cache: read failed").Len() == 0 {
		t.Errorf("the cache fault was not logged: %v", logs.All())
	}
}

func newStack(t *testing.T) *stack {
	t.Helper()
	return newStackWith(t, support.Redis(t).Endpoint, zap.NewNop())
}

func newStackWith(t *testing.T, endpoint string, logger *zap.Logger) *stack {
	t.Helper()
	mongoURI := support.Mongo(t).URI
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	dbClient, err := db.Connect(ctx, mongoURI, testDatabase, db.PoolConfig{})
	if err != nil {
		t.Fatalf("db.Connect: %v", err)
	}
	t.Cleanup(func() { _ = dbClient.Disconnect(context.Background()) })

	repo, err := repository.New(ctx, dbClient.Database(), observability.NullTelemetry{})
	if err != nil {
		t.Fatalf("repository.New: %v", err)
	}

	cacheClient, err := client.New(endpoint, client.PoolConfig{})
	if err != nil {
		t.Fatalf("client.New: %v", err)
	}
	if err := cacheClient.Ping(ctx); err != nil {
		t.Fatalf("client.Ping: %v", err)
	}
	t.Cleanup(func() { _ = cacheClient.Disconnect(context.Background()) })

	opts, err := driver.ParseURL(endpoint)
	if err != nil {
		t.Fatalf("parse the redis endpoint: %v", err)
	}
	raw := driver.NewClient(opts)
	t.Cleanup(func() { _ = raw.Close() })

	cached := svccache.NewCachedChats(svccache.CachedChatsDependencies{Repo: repo, Config: decorator.Config{Store: store.NewRedis(cacheClient.Raw()), Locker: lock.NewRedis(cacheClient.Raw()), Flights: coalescer.NewFlightGroup(), Policy: lock.NewPolicy(10 * time.Second), QueryTimeout: 3 * time.Second, Logger: logger, Telemetry: observability.NullTelemetry{}}})

	return &stack{
		service: chatservice.NewChatService(chatservice.ChatDependencies{Chats: cached}),
		redis:   raw,
	}
}

func owner() string {
	return "owner-" + uuid.NewString()
}

func testContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	return ctx
}
