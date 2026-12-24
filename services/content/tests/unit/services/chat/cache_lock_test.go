package services_test

import (
	"context"
	"go.uber.org/zap"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	chatmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/chat"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	chatrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/chat"
	svccache "github.com/kunalPisolkar24/topos/services/content/internal/services/cache"
	chatservice "github.com/kunalPisolkar24/topos/services/content/internal/services/chat"
)

type passthroughCoalescer struct{}

func (passthroughCoalescer) Do(ctx context.Context, _ string, fn func(context.Context) (any, error)) (any, error) {
	return fn(ctx)
}

type singleHolderLocker struct {
	mu   sync.Mutex
	held map[string]bool
}

func newSingleHolderLocker() *singleHolderLocker {
	return &singleHolderLocker{held: map[string]bool{}}
}

func (l *singleHolderLocker) Acquire(_ context.Context, key string, _ time.Duration) (string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.held[key] {
		return "", lock.ErrLockHeld
	}
	l.held[key] = true
	return key, nil
}

func (l *singleHolderLocker) Release(_ context.Context, key, _ string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.held, key)
	return nil
}

type stampedeCache struct {
	mu     sync.Mutex
	chats  map[string]chatmodels.Chat
	misses map[string]bool
}

func (c *stampedeCache) Chat(_ context.Context, chatID string) (chatmodels.Chat, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	chat, ok := c.chats[chatID]
	return chat, ok, nil
}

func (c *stampedeCache) PutChat(_ context.Context, chat chatmodels.Chat) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.chats[chat.ID] = chat
	return nil
}

func (c *stampedeCache) ChatList(context.Context, string) (chatmodels.ChatListPage, bool, error) {
	return chatmodels.ChatListPage{}, false, nil
}
func (c *stampedeCache) PutChatList(context.Context, string, chatmodels.ChatListPage) error {
	return nil
}
func (c *stampedeCache) Head(context.Context, string) (chatmodels.Page, bool, error) {
	return chatmodels.Page{}, false, nil
}
func (c *stampedeCache) PutHead(context.Context, string, chatmodels.Page) error { return nil }
func (c *stampedeCache) InvalidateMeta(context.Context, string) error           { return nil }
func (c *stampedeCache) InvalidateChat(context.Context, string) error           { return nil }
func (c *stampedeCache) InvalidateOwner(context.Context, string) error          { return nil }

func (c *stampedeCache) Missing(_ context.Context, ownerID, chatID string) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.misses[ownerID+":"+chatID], nil
}

func (c *stampedeCache) MarkMissing(_ context.Context, ownerID, chatID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.misses[ownerID+":"+chatID] = true
	return nil
}

func (c *stampedeCache) ClearMissing(_ context.Context, ownerID, chatID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.misses, ownerID+":"+chatID)
	return nil
}

type stampedeRepo struct {
	chats atomic.Int32
}

func (r *stampedeRepo) Chat(_ context.Context, ownerID, chatID string) (chatmodels.Chat, error) {
	r.chats.Add(1)
	time.Sleep(20 * time.Millisecond)
	return chatmodels.Chat{ID: chatID, UserID: ownerID, Title: "filled"}, nil
}

func (r *stampedeRepo) CreateChat(context.Context, string, string) (chatmodels.Chat, error) {
	return chatmodels.Chat{}, nil
}
func (r *stampedeRepo) Chats(context.Context, chatrepo.ListChatsInput) ([]chatmodels.ChatSummary, string, error) {
	return nil, "", nil
}
func (r *stampedeRepo) RenameChat(context.Context, string, string, string) (chatmodels.ChatSummary, error) {
	return chatmodels.ChatSummary{}, nil
}
func (r *stampedeRepo) DeleteChat(context.Context, string, string) error { return nil }
func (r *stampedeRepo) SaveUserMessage(context.Context, string, chatmodels.Message) (chatmodels.Message, error) {
	return chatmodels.Message{}, nil
}
func (r *stampedeRepo) SaveAssistantMessage(context.Context, string, chatmodels.Message) (chatmodels.Message, error) {
	return chatmodels.Message{}, nil
}
func (r *stampedeRepo) ChatHistory(context.Context, chatrepo.ChatHistoryInput) ([]chatmodels.Message, string, error) {
	return nil, "", nil
}

func TestConcurrentColdReadsFetchTheSourceOnce(t *testing.T) {
	repo := &stampedeRepo{}
	entries := &stampedeCache{chats: map[string]chatmodels.Chat{}, misses: map[string]bool{}}
	cached := svccache.NewCachedChat(svccache.CachedChatDependencies{
		Repo: repo, Cache: entries, Locker: newSingleHolderLocker(), Flights: passthroughCoalescer{},
		Policy: lock.NewPolicy(time.Second), Logger: zap.NewNop(), Telemetry: observability.NullTelemetry{},
	})
	service := chatservice.NewChatService(chatservice.Dependencies{Repo: cached})

	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			chat, _, _, err := service.GetChat(context.Background(), "owner-1", "chat-1")
			if err != nil {
				t.Errorf("GetChat: %v", err)
				return
			}
			if chat.Title != "filled" {
				t.Errorf("title = %q, want the filled chat", chat.Title)
			}
		}()
	}
	wg.Wait()

	if got := repo.chats.Load(); got != 1 {
		t.Errorf("source reads = %d, want exactly one", got)
	}
}
