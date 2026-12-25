package services_test

import (
	"context"
	"errors"
	"go.uber.org/zap"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	chatmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/chats"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/coalescer"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/decorator"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/keys"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	chatsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/chats"
	svccache "github.com/kunalPisolkar24/topos/services/content/internal/services/cache"
	chatservice "github.com/kunalPisolkar24/topos/services/content/internal/services/chats"
)

type fakeRepository struct {
	createChat           func(ctx context.Context, ownerID, title string) (chatmodels.Chat, error)
	chat                 func(ctx context.Context, ownerID, chatID string) (chatmodels.Chat, error)
	chats                func(ctx context.Context, in chatsrepo.ListChatsInput) ([]chatmodels.ChatSummary, string, error)
	renameChat           func(ctx context.Context, ownerID, chatID, title string) (chatmodels.ChatSummary, error)
	deleteChat           func(ctx context.Context, ownerID, chatID string) error
	saveUserMessage      func(ctx context.Context, ownerID string, msg chatmodels.Message) (chatmodels.Message, error)
	saveAssistantMessage func(ctx context.Context, ownerID string, msg chatmodels.Message) (chatmodels.Message, error)
	chatHistory          func(ctx context.Context, in chatsrepo.ChatHistoryInput) ([]chatmodels.Message, string, error)

	calls []string
}

func (f *fakeRepository) CreateChat(ctx context.Context, ownerID, title string) (chatmodels.Chat, error) {
	f.calls = append(f.calls, "CreateChat")
	if f.createChat == nil {
		return chatmodels.Chat{}, nil
	}
	return f.createChat(ctx, ownerID, title)
}

func (f *fakeRepository) Chat(ctx context.Context, ownerID, chatID string) (chatmodels.Chat, error) {
	f.calls = append(f.calls, "Chat")
	if f.chat == nil {
		return chatmodels.Chat{}, models.ErrNotFound
	}
	return f.chat(ctx, ownerID, chatID)
}

func (f *fakeRepository) Chats(ctx context.Context, in chatsrepo.ListChatsInput) ([]chatmodels.ChatSummary, string, error) {
	f.calls = append(f.calls, "Chats")
	if f.chats == nil {
		return nil, "", nil
	}
	return f.chats(ctx, in)
}

func (f *fakeRepository) RenameChat(ctx context.Context, ownerID, chatID, title string) (chatmodels.ChatSummary, error) {
	f.calls = append(f.calls, "RenameChat")
	if f.renameChat == nil {
		return chatmodels.ChatSummary{}, nil
	}
	return f.renameChat(ctx, ownerID, chatID, title)
}

func (f *fakeRepository) DeleteChat(ctx context.Context, ownerID, chatID string) error {
	f.calls = append(f.calls, "DeleteChat")
	if f.deleteChat == nil {
		return nil
	}
	return f.deleteChat(ctx, ownerID, chatID)
}

func (f *fakeRepository) SaveUserMessage(ctx context.Context, ownerID string, msg chatmodels.Message) (chatmodels.Message, error) {
	f.calls = append(f.calls, "SaveUserMessage")
	if f.saveUserMessage == nil {
		return msg, nil
	}
	return f.saveUserMessage(ctx, ownerID, msg)
}

func (f *fakeRepository) SaveAssistantMessage(ctx context.Context, ownerID string, msg chatmodels.Message) (chatmodels.Message, error) {
	f.calls = append(f.calls, "SaveAssistantMessage")
	if f.saveAssistantMessage == nil {
		return msg, nil
	}
	return f.saveAssistantMessage(ctx, ownerID, msg)
}

func (f *fakeRepository) ChatHistory(ctx context.Context, in chatsrepo.ChatHistoryInput) ([]chatmodels.Message, string, error) {
	f.calls = append(f.calls, "ChatHistory")
	if f.chatHistory == nil {
		return nil, "", nil
	}
	return f.chatHistory(ctx, in)
}

func countOf(calls []string, name string) int {
	total := 0
	for _, call := range calls {
		if call == name {
			total++
		}
	}
	return total
}

type fakeStore struct {
	mu   sync.Mutex
	data map[string]any

	readErr  error
	writeErr error

	listReads  int
	listWrites int

	invalidated []string
}

func newFakeStore() *fakeStore {
	return &fakeStore{data: map[string]any{}}
}

func newFakeCache() *fakeStore {
	return newFakeStore()
}

func isListKey(key string) bool {
	return strings.HasPrefix(key, "chats:user:") && strings.HasSuffix(key, ":chats")
}

func (f *fakeStore) Get(_ context.Context, key string, into any) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if isListKey(key) {
		f.listReads++
	}
	if f.readErr != nil {
		return false, f.readErr
	}
	value, ok := f.data[key]
	if !ok {
		return false, nil
	}
	if !assignFakeValue(reflect.ValueOf(into).Elem(), value) {
		return false, nil
	}
	return true, nil
}

func assignFakeValue(target reflect.Value, stored any) bool {
	source := reflect.ValueOf(stored)
	if source.Type() == target.Type() {
		target.Set(source)
		return true
	}
	if target.Kind() != reflect.Struct || source.Kind() != reflect.Struct {
		return false
	}
	for i := 0; i < target.NumField(); i++ {
		field := target.Type().Field(i)
		if !field.IsExported() {
			continue
		}
		sourceField := source.FieldByName(field.Name)
		if !sourceField.IsValid() || !sourceField.Type().AssignableTo(field.Type) {
			return false
		}
		target.Field(i).Set(sourceField)
	}
	return true
}

func (f *fakeStore) Set(_ context.Context, key string, value any, _ time.Duration) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if isListKey(key) {
		f.listWrites++
	}
	if f.writeErr != nil {
		return f.writeErr
	}
	f.data[key] = value
	return nil
}

func (f *fakeStore) Delete(_ context.Context, keys ...string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.writeErr != nil {
		return f.writeErr
	}
	for _, key := range keys {
		delete(f.data, key)
		f.invalidated = append(f.invalidated, key)
	}
	return nil
}

type fakeChatEnvelope struct {
	Version int             `json:"v"`
	Chat    chatmodels.Chat `json:"chat"`
}

type fakeListEnvelope struct {
	Version int                     `json:"v"`
	Page    chatmodels.ChatListPage `json:"page"`
}

type fakeHeadEnvelope struct {
	Version int             `json:"v"`
	Page    chatmodels.Page `json:"page"`
}

func (f *fakeStore) seedChat(chat chatmodels.Chat) {
	f.data[keys.DataKey(keys.ChatResource(chat.ID))] = fakeChatEnvelope{Version: 1, Chat: chat}
}

func (f *fakeStore) seedHead(chatID string, page chatmodels.Page) {
	f.data[keys.DataKey(keys.ChatHeadResource(chatID))] = fakeHeadEnvelope{Version: 1, Page: page}
}

func (f *fakeStore) seedList(ownerID string, page chatmodels.ChatListPage) {
	f.data[keys.DataKey(keys.OwnerChatsResource(ownerID))] = fakeListEnvelope{Version: 1, Page: page}
}

func (f *fakeStore) hasChat(chatID string) bool {
	_, ok := f.data[keys.DataKey(keys.ChatResource(chatID))]
	return ok
}

func (f *fakeStore) hasHead(chatID string) bool {
	_, ok := f.data[keys.DataKey(keys.ChatHeadResource(chatID))]
	return ok
}

func (f *fakeStore) hasList(ownerID string) bool {
	_, ok := f.data[keys.DataKey(keys.OwnerChatsResource(ownerID))]
	return ok
}

func (f *fakeStore) storedListCount(ownerID string) int {
	var entry fakeListEnvelope
	stored, ok := f.data[keys.DataKey(keys.OwnerChatsResource(ownerID))]
	if !ok || !assignFakeValue(reflect.ValueOf(&entry).Elem(), stored) {
		return -1
	}
	return len(entry.Page.Chats)
}

type allowAllLocker struct{}

func (allowAllLocker) Acquire(context.Context, string, time.Duration) (string, error) {
	return "fake", nil
}

func (allowAllLocker) Release(context.Context, string, string) error { return nil }

func fakeDecoratorConfig(store *fakeStore, telemetry observability.Telemetry) decorator.Config {
	return decorator.Config{
		Store:        store,
		Locker:       allowAllLocker{},
		Policy:       testPolicy(),
		Flights:      coalescer.NewFlightGroup(),
		QueryTimeout: 3 * time.Second,
		Telemetry:    telemetry,
		Logger:       zap.NewNop(),
	}
}

func newService(repo chatsrepo.ChatRepository, cachePlane *fakeStore) chatservice.ChatService {
	return newServiceWithTelemetry(repo, cachePlane, observability.NullTelemetry{})
}

func newServiceWithTelemetry(repo chatsrepo.ChatRepository, cachePlane *fakeStore, telemetry observability.Telemetry) chatservice.ChatService {
	cached := svccache.NewCachedChats(svccache.CachedChatsDependencies{
		Repo: repo, Config: fakeDecoratorConfig(cachePlane, telemetry),
	})
	return chatservice.NewChatService(chatservice.ChatDependencies{Chats: cached})
}

func testPolicy() lock.Policy {
	return lock.NewPolicy(10 * time.Second)
}

func TestCreateChatDerivesTheTitleAndStoresTheFirstMessage(t *testing.T) {
	var savedTitle string
	var savedMessage chatmodels.Message
	repo := &fakeRepository{
		createChat: func(_ context.Context, ownerID, title string) (chatmodels.Chat, error) {
			savedTitle = title
			return chatmodels.Chat{ID: "chat-1", UserID: ownerID, Title: title}, nil
		},
		saveUserMessage: func(_ context.Context, _ string, msg chatmodels.Message) (chatmodels.Message, error) {
			savedMessage = msg
			return msg, nil
		},
	}
	entries := newFakeCache()
	service := newService(repo, entries)

	chat, err := service.CreateChat(context.Background(), "owner-1", "  how does the cursor work?  ")
	if err != nil {
		t.Fatalf("CreateChat: %v", err)
	}
	if savedTitle != "how does the cursor work?" {
		t.Errorf("title = %q, want the trimmed initial message", savedTitle)
	}
	if savedMessage.ChatID != "chat-1" {
		t.Errorf("first message chat = %q, want %q", savedMessage.ChatID, "chat-1")
	}
	if savedMessage.Content != "  how does the cursor work?  " {
		t.Errorf("first message content = %q, want the original message", savedMessage.Content)
	}
	if chat.ID != "chat-1" {
		t.Errorf("chat id = %q, want %q", chat.ID, "chat-1")
	}
	if !slices.Contains(entries.invalidated, "chats:user:owner-1:chats") {
		t.Errorf("invalidated = %v, want the owner's list dropped", entries.invalidated)
	}
}

func TestCreateChatRejectsAnEmptyMessage(t *testing.T) {
	repo := &fakeRepository{}
	service := newService(repo, newFakeCache())

	_, err := service.CreateChat(context.Background(), "owner-1", "   ")
	var validation *chatmodels.ValidationError
	if !errors.As(err, &validation) {
		t.Fatalf("err = %v, want a validation error", err)
	}
	if len(repo.calls) != 0 {
		t.Errorf("repository calls = %v, want none", repo.calls)
	}
}

func TestGetChatServesTheSecondCallFromTheCache(t *testing.T) {
	repo := &fakeRepository{
		chat: func(_ context.Context, ownerID, chatID string) (chatmodels.Chat, error) {
			return chatmodels.Chat{ID: chatID, UserID: ownerID, Title: "a title"}, nil
		},
		chatHistory: func(_ context.Context, in chatsrepo.ChatHistoryInput) ([]chatmodels.Message, string, error) {
			return []chatmodels.Message{{ID: "m1", ChatID: in.ChatID, Role: chatmodels.RoleUser, Content: "hello"}}, "cursor-1", nil
		},
	}
	service := newService(repo, newFakeCache())

	chat, messages, cursor, err := service.GetChat(context.Background(), "owner-1", "chat-1")
	if err != nil {
		t.Fatalf("GetChat: %v", err)
	}
	if chat.Title != "a title" {
		t.Errorf("title = %q, want %q", chat.Title, "a title")
	}
	if len(messages) != 1 || messages[0].Content != "hello" {
		t.Errorf("messages = %+v, want the head page", messages)
	}
	if cursor != "cursor-1" {
		t.Errorf("cursor = %q, want %q", cursor, "cursor-1")
	}

	if _, _, _, err := service.GetChat(context.Background(), "owner-1", "chat-1"); err != nil {
		t.Fatalf("GetChat: %v", err)
	}
	if calls := countOf(repo.calls, "Chat"); calls != 1 {
		t.Errorf("chat reads = %d, want 1; the second call came from the cache", calls)
	}
	if calls := countOf(repo.calls, "ChatHistory"); calls != 1 {
		t.Errorf("history reads = %d, want 1; the second call came from the cache", calls)
	}
}

func TestGetChatRejectsAnotherOwnerOnACacheHit(t *testing.T) {
	repo := &fakeRepository{}
	entries := newFakeCache()
	entries.seedChat(chatmodels.Chat{ID: "chat-1", UserID: "owner-2", Title: "private"})
	service := newService(repo, entries)

	_, _, _, err := service.GetChat(context.Background(), "owner-1", "chat-1")
	if !errors.Is(err, models.ErrNotFound) {
		t.Fatalf("err = %v, want %v", err, models.ErrNotFound)
	}
	if len(repo.calls) != 0 {
		t.Errorf("repository calls = %v, want none", repo.calls)
	}
}

func TestListChatsTrimsToTheLimit(t *testing.T) {
	base := time.Date(2026, 1, 2, 3, 0, 0, 0, time.UTC)
	repo := &fakeRepository{
		chats: func(_ context.Context, _ chatsrepo.ListChatsInput) ([]chatmodels.ChatSummary, string, error) {
			return []chatmodels.ChatSummary{
				{ID: "c3", UpdatedAt: base.Add(3 * time.Second)},
				{ID: "c2", UpdatedAt: base.Add(2 * time.Second)},
				{ID: "c1", UpdatedAt: base},
			}, "", nil
		},
	}
	service := newService(repo, newFakeCache())

	page, err := service.ListChats(context.Background(), "owner-1", "", 2)
	if err != nil {
		t.Fatalf("ListChats: %v", err)
	}
	if len(page.Chats) != 2 {
		t.Fatalf("summaries = %d, want 2", len(page.Chats))
	}
	if page.Chats[0].ID != "c3" {
		t.Errorf("first summary = %q, want %q", page.Chats[0].ID, "c3")
	}
	if page.NextCursor == "" {
		t.Error("next cursor is empty, want one that chains to the remaining chat")
	}

	if _, err := service.ListChats(context.Background(), "owner-1", "", 2); err != nil {
		t.Fatalf("ListChats: %v", err)
	}
	if calls := countOf(repo.calls, "Chats"); calls != 1 {
		t.Errorf("list reads = %d, want 1; the second call came from the cache", calls)
	}
}

func TestRenameChatInvalidatesTheMetaAndTheOwnerList(t *testing.T) {
	repo := &fakeRepository{
		renameChat: func(_ context.Context, _ string, chatID, title string) (chatmodels.ChatSummary, error) {
			return chatmodels.ChatSummary{ID: chatID, Title: title}, nil
		},
	}
	entries := newFakeCache()
	entries.seedChat(chatmodels.Chat{ID: "chat-1", UserID: "owner-1"})
	entries.seedHead("chat-1", chatmodels.Page{Messages: []chatmodels.Message{{ID: "m1"}}})
	service := newService(repo, entries)

	if _, err := service.RenameChat(context.Background(), "owner-1", "chat-1", "a new title"); err != nil {
		t.Fatalf("RenameChat: %v", err)
	}
	if entries.hasChat("chat-1") {
		t.Error("the chat meta survived, want it dropped")
	}
	if !entries.hasHead("chat-1") {
		t.Error("the head page was dropped, want it to survive a rename")
	}
	if !slices.Contains(entries.invalidated, "chats:user:owner-1:chats") {
		t.Errorf("invalidated = %v, want the owner's list dropped", entries.invalidated)
	}
}

func TestRenameChatRejectsAnEmptyTitle(t *testing.T) {
	repo := &fakeRepository{}
	service := newService(repo, newFakeCache())

	_, err := service.RenameChat(context.Background(), "owner-1", "chat-1", "  ")
	var validation *chatmodels.ValidationError
	if !errors.As(err, &validation) {
		t.Fatalf("err = %v, want a validation error", err)
	}
	if len(repo.calls) != 0 {
		t.Errorf("repository calls = %v, want none", repo.calls)
	}
}

func TestDeleteChatInvalidatesTheChatAndTheOwnerList(t *testing.T) {
	repo := &fakeRepository{}
	entries := newFakeCache()
	entries.seedChat(chatmodels.Chat{ID: "chat-1", UserID: "owner-1"})
	entries.seedHead("chat-1", chatmodels.Page{Messages: []chatmodels.Message{{ID: "m1"}}})
	service := newService(repo, entries)

	if err := service.DeleteChat(context.Background(), "owner-1", "chat-1"); err != nil {
		t.Fatalf("DeleteChat: %v", err)
	}
	if entries.hasHead("chat-1") {
		t.Error("the head page survived, want it dropped")
	}
	if !slices.Contains(entries.invalidated, "chats:chat:chat-1") {
		t.Errorf("invalidated = %v, want the chat dropped", entries.invalidated)
	}
	if !slices.Contains(entries.invalidated, "chats:user:owner-1:chats") {
		t.Errorf("invalidated = %v, want the owner's list dropped", entries.invalidated)
	}
}

func TestSaveUserMessageValidatesAndInvalidates(t *testing.T) {
	repo := &fakeRepository{}
	entries := newFakeCache()
	service := newService(repo, entries)

	if _, err := service.SaveUserMessage(context.Background(), chatservice.SaveUserMessageInput{OwnerID: "owner-1", ChatID: "chat-1", MessageID: "m1", Content: "", CreatedAt: time.Time{}}); err == nil {
		t.Fatal("SaveUserMessage = nil error, want a validation failure")
	}
	if len(repo.calls) != 0 {
		t.Errorf("repository calls = %v, want none", repo.calls)
	}

	if _, err := service.SaveUserMessage(context.Background(), chatservice.SaveUserMessageInput{OwnerID: "owner-1", ChatID: "chat-1", MessageID: "m1", Content: "hello", CreatedAt: time.Time{}}); err != nil {
		t.Fatalf("SaveUserMessage: %v", err)
	}
	if !slices.Contains(entries.invalidated, "chats:chat:chat-1") {
		t.Errorf("invalidated = %v, want the chat dropped", entries.invalidated)
	}
}

func TestSaveAssistantMessageRejectsAnEmptyAnswer(t *testing.T) {
	repo := &fakeRepository{}
	service := newService(repo, newFakeCache())

	_, err := service.SaveAssistantMessage(context.Background(), chatservice.SaveAssistantMessageInput{OwnerID: "owner-1", ChatID: "chat-1", MessageID: "a1", CreatedAt: time.Time{}, Content: ""})
	var validation *chatmodels.ValidationError
	if !errors.As(err, &validation) {
		t.Fatalf("err = %v, want a validation error", err)
	}
	if len(repo.calls) != 0 {
		t.Errorf("repository calls = %v, want none", repo.calls)
	}
}

func TestSaveAssistantMessageInvalidatesTheChat(t *testing.T) {
	repo := &fakeRepository{}
	entries := newFakeCache()
	service := newService(repo, entries)

	if _, err := service.SaveAssistantMessage(context.Background(), chatservice.SaveAssistantMessageInput{OwnerID: "owner-1", ChatID: "chat-1", MessageID: "a1", CreatedAt: time.Time{}, Content: "grounded answer", CitedPostIDs: []string{"post-1"}}); err != nil {
		t.Fatalf("SaveAssistantMessage: %v", err)
	}
	if !slices.Contains(entries.invalidated, "chats:chat:chat-1") {
		t.Errorf("invalidated = %v, want the chat dropped", entries.invalidated)
	}
}

func TestGetChatHistoryCachesTheFirstPageAndBypassesTheCacheForCursorPages(t *testing.T) {
	repo := &fakeRepository{
		chat: func(_ context.Context, ownerID, chatID string) (chatmodels.Chat, error) {
			return chatmodels.Chat{ID: chatID, UserID: ownerID}, nil
		},
		chatHistory: func(_ context.Context, in chatsrepo.ChatHistoryInput) ([]chatmodels.Message, string, error) {
			if in.Cursor != "" {
				return []chatmodels.Message{{ID: "m3", ChatID: in.ChatID}}, "cursor-2", nil
			}
			return []chatmodels.Message{{ID: "m1", ChatID: in.ChatID}}, "cursor-1", nil
		},
	}
	service := newService(repo, newFakeCache())

	messages, cursor, err := service.GetChatHistory(context.Background(), chatservice.GetChatHistoryInput{OwnerID: "owner-1", ChatID: "chat-1", Cursor: "", Limit: 10})
	if err != nil {
		t.Fatalf("GetChatHistory: %v", err)
	}
	if len(messages) != 1 || messages[0].ID != "m1" {
		t.Errorf("messages = %+v, want the first page", messages)
	}
	if cursor != "cursor-1" {
		t.Errorf("cursor = %q, want %q", cursor, "cursor-1")
	}

	if _, _, err := service.GetChatHistory(context.Background(), chatservice.GetChatHistoryInput{OwnerID: "owner-1", ChatID: "chat-1", Cursor: "", Limit: 10}); err != nil {
		t.Fatalf("GetChatHistory: %v", err)
	}
	if calls := countOf(repo.calls, "ChatHistory"); calls != 1 {
		t.Errorf("history reads = %d, want 1; the second first page came from the cache", calls)
	}

	if _, cursor, err := service.GetChatHistory(context.Background(), chatservice.GetChatHistoryInput{OwnerID: "owner-1", ChatID: "chat-1", Cursor: "cursor-1", Limit: 10}); err != nil {
		t.Fatalf("GetChatHistory: %v", err)
	} else if cursor != "cursor-2" {
		t.Errorf("cursor = %q, want %q", cursor, "cursor-2")
	}
	if calls := countOf(repo.calls, "ChatHistory"); calls != 2 {
		t.Errorf("history reads = %d, want 2; a cursor page reads the source", calls)
	}
}

func TestGetChatHistoryTrimsTheCachedPageAndDerivesItsCursor(t *testing.T) {
	repo := &fakeRepository{
		chat: func(_ context.Context, ownerID, chatID string) (chatmodels.Chat, error) {
			return chatmodels.Chat{ID: chatID, UserID: ownerID}, nil
		},
		chatHistory: func(_ context.Context, in chatsrepo.ChatHistoryInput) ([]chatmodels.Message, string, error) {
			return []chatmodels.Message{
				{ID: "m3", ChatID: in.ChatID, CreatedAt: time.Date(2026, 1, 2, 3, 0, 3, 0, time.UTC)},
				{ID: "m2", ChatID: in.ChatID, CreatedAt: time.Date(2026, 1, 2, 3, 0, 2, 0, time.UTC)},
				{ID: "m1", ChatID: in.ChatID, CreatedAt: time.Date(2026, 1, 2, 3, 0, 1, 0, time.UTC)},
			}, "cursor-at-m1", nil
		},
	}
	service := newService(repo, newFakeCache())

	messages, cursor, err := service.GetChatHistory(context.Background(), chatservice.GetChatHistoryInput{OwnerID: "owner-1", ChatID: "chat-1", Cursor: "", Limit: 2})
	if err != nil {
		t.Fatalf("GetChatHistory: %v", err)
	}
	if len(messages) != 2 {
		t.Fatalf("messages = %d, want 2", len(messages))
	}
	if messages[0].ID != "m3" || messages[1].ID != "m2" {
		t.Errorf("messages = %+v, want the newest two", messages)
	}
	if cursor == "cursor-at-m1" {
		t.Error("cursor = the full page's cursor, want one that chains to the trimmed page")
	}
	if cursor == "" {
		t.Error("cursor is empty, want one that chains to the trimmed page")
	}
}

func TestACacheReadFaultDegradesToTheRepository(t *testing.T) {
	repo := &fakeRepository{
		chat: func(_ context.Context, ownerID, chatID string) (chatmodels.Chat, error) {
			return chatmodels.Chat{ID: chatID, UserID: ownerID, Title: "a title"}, nil
		},
		chatHistory: func(_ context.Context, in chatsrepo.ChatHistoryInput) ([]chatmodels.Message, string, error) {
			return []chatmodels.Message{{ID: "m1", ChatID: in.ChatID}}, "", nil
		},
	}
	entries := newFakeCache()
	entries.readErr = errors.New("redis is down")
	service := newService(repo, entries)

	chat, messages, _, err := service.GetChat(context.Background(), "owner-1", "chat-1")
	if err != nil {
		t.Fatalf("GetChat: %v", err)
	}
	if chat.Title != "a title" {
		t.Errorf("title = %q, want %q", chat.Title, "a title")
	}
	if len(messages) != 1 {
		t.Errorf("messages = %+v, want the head page from the repository", messages)
	}
}

func TestACacheInvalidationFaultIsAbsorbed(t *testing.T) {
	repo := &fakeRepository{}
	entries := newFakeCache()
	entries.writeErr = errors.New("redis is down")
	service := newService(repo, entries)

	if err := service.DeleteChat(context.Background(), "owner-1", "chat-1"); err != nil {
		t.Fatalf("DeleteChat: %v", err)
	}
}

func TestListChatsNormalizesAnEmptyCachedPage(t *testing.T) {
	repo := &fakeRepository{}
	service := newService(repo, newFakeCache())

	if _, err := service.ListChats(context.Background(), "owner-1", "", 10); err != nil {
		t.Fatalf("ListChats: %v", err)
	}
	page, err := service.ListChats(context.Background(), "owner-1", "", 10)
	if err != nil {
		t.Fatalf("ListChats cached: %v", err)
	}
	if page.Chats == nil {
		t.Error("cached page Chats = nil, want an empty slice")
	}
	if calls := countOf(repo.calls, "Chats"); calls != 1 {
		t.Errorf("list reads = %d, want 1; the second call came from the cache", calls)
	}
}
