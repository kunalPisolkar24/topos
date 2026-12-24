package services_test

import (
	"context"
	"go.uber.org/zap"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	chatmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/chats"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/decorator"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	chatrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/chats"
	svccache "github.com/kunalPisolkar24/topos/services/content/internal/services/cache"
	chatservice "github.com/kunalPisolkar24/topos/services/content/internal/services/chats"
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
	cached := svccache.NewCachedChats(svccache.CachedChatsDependencies{
		Repo: repo, Config: decorator.Config{
			Store: newFakeStore(), Locker: newSingleHolderLocker(), Flights: passthroughCoalescer{},
			Policy: lock.NewPolicy(time.Second), QueryTimeout: 3 * time.Second, Logger: zap.NewNop(), Telemetry: observability.NullTelemetry{},
		},
	})
	service := chatservice.NewChatService(chatservice.ChatDependencies{Chats: cached})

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
