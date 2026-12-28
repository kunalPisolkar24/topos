package router_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/content/graph"
	"github.com/kunalPisolkar24/topos/services/content/internal/config"
	ratelimit "github.com/kunalPisolkar24/topos/services/content/internal/handlers/middlewares/ratelimit"
	eventmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/events"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/client"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/coalescer"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/decorator"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/limiter"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/store"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/db"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/content/internal/repository"
	eventsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/events"
	"github.com/kunalPisolkar24/topos/services/content/internal/router"
	svccache "github.com/kunalPisolkar24/topos/services/content/internal/services/cache"
	chatservice "github.com/kunalPisolkar24/topos/services/content/internal/services/chats"
	interactionservice "github.com/kunalPisolkar24/topos/services/content/internal/services/interactions"
	postservice "github.com/kunalPisolkar24/topos/services/content/internal/services/posts"
	tagservice "github.com/kunalPisolkar24/topos/services/content/internal/services/tags"
	"github.com/kunalPisolkar24/topos/services/content/tests/integration/support"
)

const (
	testAPIKey    = "key-0123456789abcdef79"
	testDatabase  = "content_db_test"
	defaultCreate = 10
	defaultWrite  = 60
)

func TestMain(m *testing.M) {
	support.Main(m)
}

type stack struct {
	http    *http.Client
	baseURL string
	events  eventsrepo.EventRepository
}

type gqlEnvelope struct {
	Data   json.RawMessage `json:"data"`
	Errors []struct {
		Message    string         `json:"message"`
		Extensions map[string]any `json:"extensions"`
	} `json:"errors"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e gqlEnvelope) errCode() string {
	if len(e.Errors) > 0 {
		code, _ := e.Errors[0].Extensions["code"].(string)
		return code
	}
	return e.Code
}

func (s *stack) post(t *testing.T, apiKey, ownerID, query string, variables map[string]any) (int, gqlEnvelope) {
	t.Helper()
	body, err := json.Marshal(map[string]any{"query": query, "variables": variables})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	req, err := http.NewRequest(http.MethodPost, s.baseURL+"/graphql", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		req.Header.Set("x-api-key", apiKey)
	}
	if ownerID != "" {
		req.Header.Set("x-user-id", ownerID)
	}
	resp, err := s.http.Do(req)
	if err != nil {
		t.Fatalf("post graphql: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	var env gqlEnvelope
	if err := json.NewDecoder(resp.Body).Decode(&env); err != nil {
		t.Fatalf("decode (status %d): %v", resp.StatusCode, err)
	}
	return resp.StatusCode, env
}

func (s *stack) authed(t *testing.T, ownerID, query string, variables map[string]any) gqlEnvelope {
	t.Helper()
	_, env := s.post(t, testAPIKey, ownerID, query, variables)
	return env
}

func mustData(t *testing.T, env gqlEnvelope) {
	t.Helper()
	if len(env.Errors) > 0 {
		t.Fatalf("graphql errors = %+v", env.Errors)
	}
}

const (
	createChatMutation = `mutation($initialMessage: String!) { createChat(initialMessage: $initialMessage) { id title createdAt updatedAt } }`
	chatQuery          = `query($id: ID!) { chat(id: $id) { id title messages { id chatId role content citedPostIds createdAt } nextCursor } }`
	chatsQuery         = `query { chats { chats { id title updatedAt } nextCursor } }`
	renameMutation     = `mutation($id: ID!, $title: String!) { renameChat(id: $id, title: $title) { id title updatedAt } }`
	deleteMutation     = `mutation($id: ID!) { deleteChat(id: $id) }`
	historyQuery       = `query($chatId: ID!, $cursor: String, $limit: Int) { chatHistory(chatId: $chatId, cursor: $cursor, limit: $limit) { messages { id content } nextCursor } }`
)

func (s *stack) createChat(t *testing.T, ownerID, initialMessage string) string {
	t.Helper()
	env := s.authed(t, ownerID, createChatMutation, map[string]any{"initialMessage": initialMessage})
	var out struct {
		CreateChat struct {
			ID string `json:"id"`
		} `json:"createChat"`
	}
	if len(env.Errors) > 0 {
		t.Fatalf("createChat errors = %+v", env.Errors)
	}
	if err := json.Unmarshal(env.Data, &out); err != nil {
		t.Fatalf("decode data: %v", err)
	}
	return out.CreateChat.ID
}

func TestAMissingAPIKeyIsRejected(t *testing.T) {
	stack := newStack(t)

	status, env := stack.post(t, "", owner(), chatsQuery, nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", status, http.StatusUnauthorized)
	}
	if env.errCode() != "UNAUTHENTICATED" {
		t.Fatalf("code = %q, want UNAUTHENTICATED", env.errCode())
	}
}

func TestAWrongAPIKeyIsRejected(t *testing.T) {
	stack := newStack(t)

	status, env := stack.post(t, "wrong-key-0123456789abcd", owner(), chatsQuery, nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", status, http.StatusUnauthorized)
	}
	if env.errCode() != "UNAUTHENTICATED" {
		t.Fatalf("code = %q, want UNAUTHENTICATED", env.errCode())
	}
}

func TestAMissingUserIDIsRejected(t *testing.T) {
	stack := newStack(t)

	status, env := stack.post(t, testAPIKey, "", chatsQuery, nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d", status, http.StatusOK)
	}
	if env.errCode() != "UNAUTHENTICATED" {
		t.Fatalf("code = %q, want UNAUTHENTICATED", env.errCode())
	}
}

func TestTheChatLifecycleOverTheWire(t *testing.T) {
	stack := newStack(t)
	ownerID := owner()

	type chatShape struct {
		ID       string `json:"id"`
		Title    string `json:"title"`
		Messages []struct {
			Content string `json:"content"`
		} `json:"messages"`
	}
	env := stack.authed(t, ownerID, createChatMutation, map[string]any{"initialMessage": "who wrote the retry logic"})
	var created struct {
		CreateChat chatShape `json:"createChat"`
	}
	mustData(t, env)
	if err := json.Unmarshal(env.Data, &created); err != nil {
		t.Fatalf("decode createChat: %v", err)
	}
	if created.CreateChat.ID == "" {
		t.Fatal("chat id is empty, want a server-generated id")
	}
	if created.CreateChat.Title != "who wrote the retry logic" {
		t.Errorf("title = %q, want the derived first message", created.CreateChat.Title)
	}
	chatID := created.CreateChat.ID

	env = stack.authed(t, ownerID, chatQuery, map[string]any{"id": chatID})
	var fetched struct {
		Chat chatShape `json:"chat"`
	}
	mustData(t, env)
	if err := json.Unmarshal(env.Data, &fetched); err != nil {
		t.Fatalf("decode chat: %v", err)
	}
	if fetched.Chat.Title != created.CreateChat.Title {
		t.Errorf("title = %q, want %q", fetched.Chat.Title, created.CreateChat.Title)
	}
	if len(fetched.Chat.Messages) != 1 {
		t.Fatalf("messages = %d, want the first message", len(fetched.Chat.Messages))
	}
	if fetched.Chat.Messages[0].Content != "who wrote the retry logic" {
		t.Errorf("content = %q, want the initial message", fetched.Chat.Messages[0].Content)
	}

	env = stack.authed(t, ownerID, chatsQuery, nil)
	var listed struct {
		Chats struct {
			Chats []chatShape `json:"chats"`
		} `json:"chats"`
	}
	mustData(t, env)
	if err := json.Unmarshal(env.Data, &listed); err != nil {
		t.Fatalf("decode chats: %v", err)
	}
	if len(listed.Chats.Chats) != 1 || listed.Chats.Chats[0].ID != chatID {
		t.Fatalf("chats = %+v, want the created chat", listed.Chats.Chats)
	}

	env = stack.authed(t, ownerID, renameMutation, map[string]any{"id": chatID, "title": "a clearer title"})
	var renamed struct {
		RenameChat chatShape `json:"renameChat"`
	}
	mustData(t, env)
	if err := json.Unmarshal(env.Data, &renamed); err != nil {
		t.Fatalf("decode renameChat: %v", err)
	}
	if renamed.RenameChat.Title != "a clearer title" {
		t.Errorf("title = %q, want %q", renamed.RenameChat.Title, "a clearer title")
	}

	for attempt := 1; attempt <= 2; attempt++ {
		env := stack.authed(t, ownerID, deleteMutation, map[string]any{"id": chatID})
		var out struct {
			DeleteChat bool `json:"deleteChat"`
		}
		mustData(t, env)
		if err := json.Unmarshal(env.Data, &out); err != nil {
			t.Fatalf("decode deleteChat attempt %d: %v", attempt, err)
		}
		if !out.DeleteChat {
			t.Fatalf("deleteChat attempt %d = false, want true", attempt)
		}
	}

	env = stack.authed(t, ownerID, chatQuery, map[string]any{"id": chatID})
	if env.errCode() != "NOT_FOUND" {
		t.Fatalf("chat after the delete code = %q, want NOT_FOUND", env.errCode())
	}
}

const saveUserMutation = `mutation($input: SaveUserMessageInput!) { saveUserMessage(input: $input) { id chatId role content citedPostIds createdAt } }`
const saveAssistantMutation = `mutation($input: SaveAssistantMessageInput!) { saveAssistantMessage(input: $input) { id chatId role content citedPostIds createdAt } }`

type messageShape struct {
	ID           string   `json:"id"`
	ChatID       string   `json:"chatId"`
	Role         string   `json:"role"`
	Content      string   `json:"content"`
	CitedPostIds []string `json:"citedPostIds"`
}

func TestSaveUserMessageIsInsertOnly(t *testing.T) {
	stack := newStack(t)
	ownerID := owner()
	chatID := stack.createChat(t, ownerID, "a question")
	messageID := uuid.NewString()

	env := stack.authed(t, ownerID, saveUserMutation, map[string]any{
		"input": map[string]any{"chatId": chatID, "messageId": messageID, "content": "the original"},
	})
	var saved struct {
		SaveUserMessage messageShape `json:"saveUserMessage"`
	}
	mustData(t, env)
	if err := json.Unmarshal(env.Data, &saved); err != nil {
		t.Fatalf("decode saveUserMessage: %v", err)
	}
	if saved.SaveUserMessage.Content != "the original" {
		t.Errorf("content = %q, want %q", saved.SaveUserMessage.Content, "the original")
	}

	env = stack.authed(t, ownerID, saveUserMutation, map[string]any{
		"input": map[string]any{"chatId": chatID, "messageId": messageID, "content": "a different take"},
	})
	var replay struct {
		SaveUserMessage messageShape `json:"saveUserMessage"`
	}
	mustData(t, env)
	if err := json.Unmarshal(env.Data, &replay); err != nil {
		t.Fatalf("decode replay: %v", err)
	}
	if replay.SaveUserMessage.Content != "the original" {
		t.Errorf("content = %q, want the stored %q", replay.SaveUserMessage.Content, "the original")
	}
}

func TestSaveAssistantMessageRoundTripsCitations(t *testing.T) {
	stack := newStack(t)
	ownerID := owner()
	chatID := stack.createChat(t, ownerID, "a question")
	messageID := uuid.NewString()
	input := map[string]any{
		"chatId": chatID, "messageId": messageID, "content": "grounded answer",
		"citedPostIds": []string{"post-1", "post-2"},
	}

	env := stack.authed(t, ownerID, saveAssistantMutation, map[string]any{"input": input})
	var saved struct {
		SaveAssistantMessage messageShape `json:"saveAssistantMessage"`
	}
	mustData(t, env)
	if err := json.Unmarshal(env.Data, &saved); err != nil {
		t.Fatalf("decode saveAssistantMessage: %v", err)
	}
	if saved.SaveAssistantMessage.Role != "ASSISTANT" || saved.SaveAssistantMessage.Content != "grounded answer" {
		t.Fatalf("message = %+v, want the assistant answer", saved.SaveAssistantMessage)
	}
	if len(saved.SaveAssistantMessage.CitedPostIds) != 2 || saved.SaveAssistantMessage.CitedPostIds[1] != "post-2" {
		t.Errorf("citations = %v, want the stored citations", saved.SaveAssistantMessage.CitedPostIds)
	}

	env = stack.authed(t, ownerID, saveAssistantMutation, map[string]any{"input": input})
	var replayed struct {
		SaveAssistantMessage messageShape `json:"saveAssistantMessage"`
	}
	mustData(t, env)
	if err := json.Unmarshal(env.Data, &replayed); err != nil {
		t.Fatalf("decode replay: %v", err)
	}
	if replayed.SaveAssistantMessage.ID != messageID {
		t.Errorf("replayed id = %q, want %q", replayed.SaveAssistantMessage.ID, messageID)
	}
}

func TestSaveAssistantMessageRejectsAConflictingReplay(t *testing.T) {
	stack := newStack(t)
	ownerID := owner()
	chatID := stack.createChat(t, ownerID, "a question")
	messageID := uuid.NewString()

	env := stack.authed(t, ownerID, saveAssistantMutation, map[string]any{
		"input": map[string]any{"chatId": chatID, "messageId": messageID, "content": "first answer", "citedPostIds": []string{"post-1"}},
	})
	mustData(t, env)

	env = stack.authed(t, ownerID, saveAssistantMutation, map[string]any{
		"input": map[string]any{"chatId": chatID, "messageId": messageID, "content": "different answer", "citedPostIds": []string{"post-1"}},
	})
	if env.errCode() != "FAILED_PRECONDITION" {
		t.Fatalf("code = %q, want FAILED_PRECONDITION", env.errCode())
	}
}

func TestSaveAssistantMessageRejectsAnEmptyAnswer(t *testing.T) {
	stack := newStack(t)
	ownerID := owner()
	chatID := stack.createChat(t, ownerID, "a question")

	env := stack.authed(t, ownerID, saveAssistantMutation, map[string]any{
		"input": map[string]any{"chatId": chatID, "messageId": uuid.NewString(), "content": ""},
	})
	if env.errCode() != "INVALID_ARGUMENT" {
		t.Fatalf("code = %q, want INVALID_ARGUMENT", env.errCode())
	}
}

func TestGetChatHistoryPagesByCursor(t *testing.T) {
	stack := newStack(t)
	ownerID := owner()
	chatID := stack.createChat(t, ownerID, "the first message")

	for range 4 {
		env := stack.authed(t, ownerID, saveUserMutation, map[string]any{
			"input": map[string]any{"chatId": chatID, "messageId": uuid.NewString(), "content": "another message"},
		})
		mustData(t, env)
	}

	page := func(cursor string) (count int, next *string) {
		vars := map[string]any{"chatId": chatID, "limit": 2}
		if cursor != "" {
			vars["cursor"] = cursor
		}
		env := stack.authed(t, ownerID, historyQuery, vars)
		var out struct {
			ChatHistory struct {
				Messages   []messageShape `json:"messages"`
				NextCursor *string        `json:"nextCursor"`
			} `json:"chatHistory"`
		}
		mustData(t, env)
		if err := json.Unmarshal(env.Data, &out); err != nil {
			t.Fatalf("decode chatHistory: %v", err)
		}
		return len(out.ChatHistory.Messages), out.ChatHistory.NextCursor
	}

	count, next := page("")
	if count != 2 {
		t.Fatalf("first page = %d messages, want 2", count)
	}
	if next == nil || *next == "" {
		t.Fatal("next cursor is empty, want the next page boundary")
	}

	count, next = page(*next)
	if count != 2 {
		t.Fatalf("second page = %d messages, want 2", count)
	}
	if next == nil || *next == "" {
		t.Fatal("next cursor is empty, want the next page boundary")
	}

	count, next = page(*next)
	if count != 1 {
		t.Fatalf("last page = %d messages, want 1", count)
	}
	if next != nil {
		t.Errorf("next cursor = %q, want null at the end of history", *next)
	}
}

func TestAHistoryCursorFromAnotherChatIsRejected(t *testing.T) {
	stack := newStack(t)
	ownerID := owner()
	first := stack.createChat(t, ownerID, "the first message")
	second := stack.createChat(t, ownerID, "the second message")

	env := stack.authed(t, ownerID, saveUserMutation, map[string]any{
		"input": map[string]any{"chatId": first, "messageId": uuid.NewString(), "content": "another message"},
	})
	mustData(t, env)

	env = stack.authed(t, ownerID, historyQuery, map[string]any{"chatId": first, "limit": 1})
	var page struct {
		ChatHistory struct {
			NextCursor *string `json:"nextCursor"`
		} `json:"chatHistory"`
	}
	mustData(t, env)
	if err := json.Unmarshal(env.Data, &page); err != nil {
		t.Fatalf("decode chatHistory: %v", err)
	}
	if page.ChatHistory.NextCursor == nil || *page.ChatHistory.NextCursor == "" {
		t.Fatal("next cursor is empty, want the next page boundary")
	}

	env = stack.authed(t, ownerID, historyQuery, map[string]any{
		"chatId": second, "cursor": *page.ChatHistory.NextCursor, "limit": 10,
	})
	if env.errCode() != "INVALID_ARGUMENT" {
		t.Fatalf("code = %q, want INVALID_ARGUMENT", env.errCode())
	}
}

func TestAnotherOwnersChatIsNotFound(t *testing.T) {
	stack := newStack(t)
	ownerID := owner()
	chatID := stack.createChat(t, ownerID, "private")
	other := owner()

	calls := map[string]struct {
		query string
		vars  map[string]any
	}{
		"chat":            {chatQuery, map[string]any{"id": chatID}},
		"renameChat":      {renameMutation, map[string]any{"id": chatID, "title": "hijacked"}},
		"deleteChat":      {deleteMutation, map[string]any{"id": chatID}},
		"saveUserMessage": {saveUserMutation, map[string]any{"input": map[string]any{"chatId": chatID, "messageId": uuid.NewString(), "content": "hello"}}},
	}
	for name, c := range calls {
		env := stack.authed(t, other, c.query, c.vars)
		if env.errCode() != "NOT_FOUND" {
			t.Errorf("%s code = %q, want NOT_FOUND", name, env.errCode())
		}
	}

	env := stack.authed(t, ownerID, chatQuery, map[string]any{"id": chatID})
	mustData(t, env)
}

func TestTheCreateBudgetIsEnforced(t *testing.T) {
	stack := newStackWith(t, 2, defaultWrite)
	ownerID := owner()

	for attempt := 1; attempt <= 2; attempt++ {
		env := stack.authed(t, ownerID, createChatMutation, map[string]any{"initialMessage": "a question"})
		mustData(t, env)
	}

	env := stack.authed(t, ownerID, createChatMutation, map[string]any{"initialMessage": "one too many"})
	if env.errCode() != "RATE_LIMITED" {
		t.Fatalf("code = %q, want RATE_LIMITED", env.errCode())
	}
	if len(env.Errors) == 0 {
		t.Fatal("no graphql errors, want the refusal")
	}
	ext := env.Errors[0].Extensions
	if got := ext["limit"]; got != float64(2) {
		t.Errorf("limit = %v, want 2", got)
	}
	if got := ext["remaining"]; got != float64(0) {
		t.Errorf("remaining = %v, want 0", got)
	}
	if _, ok := ext["retryAfterMs"]; !ok {
		t.Error("retryAfterMs is missing, want the window hint")
	}
	if got := ext["scope"]; got != "create" {
		t.Errorf("scope = %v, want create", got)
	}
}

func TestEachScopeDrawsFromItsOwnBudget(t *testing.T) {
	stack := newStackWith(t, 1, 1)
	ownerID := owner()
	chatID := stack.createChat(t, ownerID, "a question")

	env := stack.authed(t, ownerID, createChatMutation, map[string]any{"initialMessage": "one too many"})
	if env.errCode() != "RATE_LIMITED" {
		t.Fatalf("the second createChat code = %q, want RATE_LIMITED", env.errCode())
	}

	env = stack.authed(t, ownerID, saveUserMutation, map[string]any{
		"input": map[string]any{"chatId": chatID, "messageId": uuid.NewString(), "content": "hello"},
	})
	mustData(t, env)

	env = stack.authed(t, ownerID, saveUserMutation, map[string]any{
		"input": map[string]any{"chatId": chatID, "messageId": uuid.NewString(), "content": "one too many"},
	})
	if env.errCode() != "RATE_LIMITED" {
		t.Fatalf("the second saveUserMessage code = %q, want RATE_LIMITED", env.errCode())
	}
}

func TestTheProbesServe(t *testing.T) {
	stack := newStack(t)

	for _, path := range []string{"/api/v1/health", "/api/v1/ready"} {
		resp, err := stack.http.Get(stack.baseURL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("GET %s status = %d, want %d", path, resp.StatusCode, http.StatusOK)
		}
	}
}

func TestAMongoOutageAnswersUnavailable(t *testing.T) {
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

	stack := newStackWithMongo(t, fixture.URI)
	ownerID := owner()
	chatID := stack.createChat(t, ownerID, "a question")
	fixture.Stop(t)

	env := stack.authed(t, ownerID, chatQuery, map[string]any{"id": chatID})
	if env.errCode() != "UNAVAILABLE" {
		t.Fatalf("chat code = %q, want UNAVAILABLE", env.errCode())
	}
}

func newStack(t *testing.T) *stack {
	t.Helper()
	return newStackWith(t, defaultCreate, defaultWrite)
}

func newStackWith(t *testing.T, createLimit, writeLimit int) *stack {
	t.Helper()
	return boot(t, support.Mongo(t).URI, support.Redis(t).Endpoint, createLimit, writeLimit)
}

func newStackWithMongo(t *testing.T, mongoURI string) *stack {
	t.Helper()
	return boot(t, mongoURI, support.Redis(t).Endpoint, defaultCreate, defaultWrite)
}

func boot(t *testing.T, mongoURI, redisEndpoint string, createLimit, writeLimit int) *stack {
	t.Helper()

	t.Setenv("ENV_TYPE", "dev")
	t.Setenv("MONGO_URI", mongoURI)
	t.Setenv("MONGO_DATABASE", testDatabase)
	t.Setenv("REDIS_ENDPOINT", redisEndpoint)
	t.Setenv("API_KEY", testAPIKey)
	t.Setenv("RATE_LIMIT_CREATE_MAX", strconv.Itoa(createLimit))
	t.Setenv("RATE_LIMIT_WRITE_MAX", strconv.Itoa(writeLimit))
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("config.Load: %v", err)
	}

	bootCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	dbClient, err := db.Connect(bootCtx, cfg.MongoURI, cfg.MongoDatabase, db.PoolConfig{
		MaxPoolSize:            uint64(cfg.MongoMaxPoolSize),
		MinPoolSize:            uint64(cfg.MongoMinPoolSize),
		MaxConnIdleTime:        cfg.MongoMaxConnIdleTime,
		ConnectTimeout:         cfg.MongoConnectTimeout,
		ServerSelectionTimeout: cfg.MongoServerSelectionTimeout,
	})
	if err != nil {
		t.Fatalf("db.Connect: %v", err)
	}
	t.Cleanup(func() { _ = dbClient.Disconnect(context.Background()) })

	repo, err := repository.New(bootCtx, dbClient.Database(), observability.NullTelemetry{})
	if err != nil {
		t.Fatalf("repository.New: %v", err)
	}

	cacheClient, err := client.New(cfg.RedisEndpoint, client.PoolConfig{
		PoolSize:        cfg.RedisPoolSize,
		MinIdleConns:    cfg.RedisMinIdleConns,
		PoolTimeout:     cfg.RedisPoolTimeout,
		DialTimeout:     cfg.RedisDialTimeout,
		ReadTimeout:     cfg.RedisReadTimeout,
		WriteTimeout:    cfg.RedisWriteTimeout,
		ConnMaxIdleTime: cfg.RedisConnMaxIdleTime,
	})
	if err != nil {
		t.Fatalf("client.New: %v", err)
	}
	if err := cacheClient.Ping(bootCtx); err != nil {
		t.Fatalf("client.Ping: %v", err)
	}
	t.Cleanup(func() { _ = cacheClient.Disconnect(context.Background()) })

	cacheCfg := decorator.Config{Store: store.NewRedis(cacheClient.Raw()), Locker: lock.NewRedis(cacheClient.Raw()), Flights: coalescer.NewFlightGroup(), Policy: lock.NewPolicy(10 * time.Second), QueryTimeout: 3 * time.Second, Logger: zap.NewNop(), Telemetry: observability.NullTelemetry{}}
	cached := svccache.NewCachedChats(svccache.CachedChatsDependencies{Repo: repo, Config: cacheCfg})
	service := chatservice.NewChatService(chatservice.ChatDependencies{Chats: cached})
	cachedPosts := svccache.NewCachedPosts(svccache.CachedPostsDependencies{Repo: repo, Config: cacheCfg})
	postService := postservice.NewPostService(postservice.PostDependencies{Posts: cachedPosts, Tags: repo, Events: repo, Tx: dbClient, Logger: zap.NewNop()})
	tagService := tagservice.NewTagService(tagservice.TagDependencies{Tags: repo})
	interactionService := interactionservice.NewInteractionService(interactionservice.InteractionDependencies{Interactions: repo, Events: repo, Tx: dbClient})
	limits := ratelimit.Limits{Read: cfg.RateLimitReadMax, Create: cfg.RateLimitCreateMax, Write: cfg.RateLimitWriteMax}
	rateLimiter := ratelimit.NewRateLimiter(limiter.NewRedis(cacheClient.Raw()), limits, zap.NewNop(), observability.NullTelemetry{})
	gql := graph.NewServer(graph.NewResolver(service, postService, tagService, interactionService), graph.MiddlewareDeps{RateLimiter: rateLimiter, Telemetry: observability.NullTelemetry{}})
	srv := httptest.NewServer(router.New(router.Dependencies{Database: dbClient, GraphQL: gql, Events: repo, APIKey: cfg.APIKey, Logger: zap.NewNop(), Telemetry: observability.NullTelemetry{}}))
	t.Cleanup(srv.Close)

	return &stack{
		http:    srv.Client(),
		baseURL: srv.URL,
		events:  repo,
	}
}

func owner() string {
	return "owner-" + uuid.NewString()
}

func (s *stack) postOutbox(t *testing.T, path, apiKey string, body map[string]any) (int, []byte) {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	req, err := http.NewRequest(http.MethodPost, s.baseURL+path, bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		req.Header.Set("x-api-key", apiKey)
	}
	resp, err := s.http.Do(req)
	if err != nil {
		t.Fatalf("post %s: %v", path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	var out bytes.Buffer
	if _, err := out.ReadFrom(resp.Body); err != nil {
		t.Fatalf("read response: %v", err)
	}
	return resp.StatusCode, out.Bytes()
}

func (s *stack) claimOutbox(t *testing.T, apiKey string) (int, []map[string]any) {
	t.Helper()
	status, raw := s.postOutbox(t, "/api/v1/outbox/claim", apiKey, map[string]any{
		"claimed_by": "scheduler", "lease_seconds": 30, "limit": 10,
	})
	if status != http.StatusOK {
		t.Fatalf("claim status = %d, want 200: %s", status, raw)
	}
	var resp struct {
		Events []map[string]any `json:"events"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("decode claim: %v", err)
	}
	return status, resp.Events
}

func TestOutboxEndpointsEndToEnd(t *testing.T) {
	stack := newStack(t)
	ctx := context.Background()
	now := time.Now().UTC()

	event, err := eventmodels.NewPostEvent(eventmodels.EventTypePostDeleted, "post-1", "evt-1", 1, now)
	if err != nil {
		t.Fatalf("build event: %v", err)
	}
	if _, err := stack.events.Append(ctx, event); err != nil {
		t.Fatalf("append event: %v", err)
	}

	if status, _ := stack.postOutbox(t, "/api/v1/outbox/claim", "", map[string]any{
		"claimed_by": "scheduler", "lease_seconds": 30, "limit": 10,
	}); status != http.StatusUnauthorized {
		t.Fatalf("unauthenticated claim status = %d, want 401", status)
	}

	_, events := stack.claimOutbox(t, testAPIKey)
	if len(events) != 1 || events[0]["id"] != "evt-1" || events[0]["type"] != "post.deleted" || events[0]["topic"] != "posts" {
		t.Fatalf("unexpected claim: %v", events)
	}

	if _, events := stack.claimOutbox(t, testAPIKey); len(events) != 0 {
		t.Fatalf("leased event must not reclaim immediately: %v", events)
	}

	status, raw := stack.postOutbox(t, "/api/v1/outbox/evt-1/mark-published", testAPIKey, map[string]any{"claimed_by": "other"})
	if status != http.StatusPreconditionFailed {
		t.Fatalf("stale mark status = %d, want 412: %s", status, raw)
	}

	status, raw = stack.postOutbox(t, "/api/v1/outbox/evt-1/mark-published", testAPIKey, map[string]any{"claimed_by": "scheduler"})
	if status != http.StatusOK {
		t.Fatalf("mark-published status = %d, want 200: %s", status, raw)
	}

	if _, events := stack.claimOutbox(t, testAPIKey); len(events) != 0 {
		t.Fatalf("published event must never claim: %v", events)
	}

	event, err = eventmodels.NewPostEvent(eventmodels.EventTypePostDeleted, "post-2", "evt-2", 1, now)
	if err != nil {
		t.Fatalf("build event: %v", err)
	}
	if _, err := stack.events.Append(ctx, event); err != nil {
		t.Fatalf("append event: %v", err)
	}
	if _, events := stack.claimOutbox(t, testAPIKey); len(events) != 1 || events[0]["id"] != "evt-2" {
		t.Fatalf("unexpected claim: %v", events)
	}

	status, raw = stack.postOutbox(t, "/api/v1/outbox/evt-2/mark-failed", testAPIKey, map[string]any{
		"claimed_by": "scheduler", "error": "boom",
	})
	if status != http.StatusOK {
		t.Fatalf("mark-failed status = %d, want 200: %s", status, raw)
	}

	if _, events := stack.claimOutbox(t, testAPIKey); len(events) != 0 {
		t.Fatalf("failed event must back off before reclaim: %v", events)
	}
}
