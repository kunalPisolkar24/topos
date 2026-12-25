package router_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/content/graph"
	ratelimit "github.com/kunalPisolkar24/topos/services/content/internal/handlers/middlewares/ratelimit"
	chatmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/chats"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/limiter"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/db"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/content/internal/router"
	"github.com/kunalPisolkar24/topos/services/content/tests/support"
)

const testAPIKey = "key-0123456789abcdef79"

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

func postGraphQL(t *testing.T, baseURL, query string, variables map[string]any, apiKey, ownerID string) (int, gqlEnvelope) {
	t.Helper()
	body, err := json.Marshal(map[string]any{"query": query, "variables": variables})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	req, err := http.NewRequest(http.MethodPost, baseURL+"/graphql", bytes.NewReader(body))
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
	resp, err := http.DefaultClient.Do(req)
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

func newServer(t *testing.T, database db.Database, service testsupport.StubService) *httptest.Server {
	t.Helper()
	return newServerWithLimiter(t, database, service, testsupport.AllowAllLimiter{})
}

func newServerWithLimiter(t *testing.T, database db.Database, service testsupport.StubService, rateLimiter limiter.Limiter) *httptest.Server {
	t.Helper()
	return newServerWithLogger(t, database, service, rateLimiter, zap.NewNop())
}

func newServerWithLogger(t *testing.T, database db.Database, service testsupport.StubService, rateLimiter limiter.Limiter, logger *zap.Logger) *httptest.Server {
	t.Helper()
	limited := ratelimit.NewRateLimiter(rateLimiter, ratelimit.Limits{Read: 600, Create: 10, Write: 60}, logger, observability.NullTelemetry{})
	gql := graph.NewServer(graph.NewResolver(service, nil, nil, nil), graph.MiddlewareDeps{RateLimiter: limited, Telemetry: observability.NullTelemetry{}})
	srv := httptest.NewServer(router.New(router.Dependencies{Database: database, GraphQL: gql, APIKey: testAPIKey, Logger: logger, Telemetry: observability.NullTelemetry{}}))
	t.Cleanup(srv.Close)
	return srv
}

const chatQuery = `query($id: ID!) { chat(id: $id) { id title createdAt updatedAt messages { id chatId role content citedPostIds createdAt } nextCursor } }`

func TestGraphQLRejectsACallWithoutAnAPIKey(t *testing.T) {
	srv := newServer(t, testsupport.FakeDatabase{}, testsupport.StubService{})

	status, env := postGraphQL(t, srv.URL, chatQuery, map[string]any{"id": "chat-1"}, "", "owner-1")
	if status != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", status, http.StatusUnauthorized)
	}
	if env.errCode() != "UNAUTHENTICATED" {
		t.Fatalf("code = %q, want UNAUTHENTICATED", env.errCode())
	}
}

func TestGraphQLRejectsAWrongAPIKey(t *testing.T) {
	srv := newServer(t, testsupport.FakeDatabase{}, testsupport.StubService{})

	status, env := postGraphQL(t, srv.URL, chatQuery, map[string]any{"id": "chat-1"}, "wrong-key-0123456789abcd", "owner-1")
	if status != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", status, http.StatusUnauthorized)
	}
	if env.errCode() != "UNAUTHENTICATED" {
		t.Fatalf("code = %q, want UNAUTHENTICATED", env.errCode())
	}
}

func TestGraphQLRejectsACallWithoutAnOwner(t *testing.T) {
	srv := newServer(t, testsupport.FakeDatabase{}, testsupport.StubService{})

	status, env := postGraphQL(t, srv.URL, chatQuery, map[string]any{"id": "chat-1"}, testAPIKey, "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d", status, http.StatusOK)
	}
	if env.errCode() != "UNAUTHENTICATED" {
		t.Fatalf("code = %q, want UNAUTHENTICATED (errors=%+v)", env.errCode(), env.Errors)
	}
}

func TestGraphQLResolvesTheOwnerFromTheHeader(t *testing.T) {
	var ownerID string
	service := testsupport.StubService{
		GetChatFunc: func(_ context.Context, owner string, chatID string) (chatmodels.Chat, []chatmodels.Message, string, error) {
			ownerID = owner
			return chatmodels.Chat{ID: chatID, UserID: owner, Title: "a title"}, []chatmodels.Message{{ID: "m1", ChatID: chatID, Role: chatmodels.RoleUser, Content: "hello"}}, "cursor-1", nil
		},
	}
	srv := newServer(t, testsupport.FakeDatabase{}, service)

	status, env := postGraphQL(t, srv.URL, chatQuery, map[string]any{"id": "chat-1"}, testAPIKey, "owner-1")
	if status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	if len(env.Errors) > 0 {
		t.Fatalf("errors = %+v", env.Errors)
	}
	if ownerID != "owner-1" {
		t.Errorf("owner = %q, want %q", ownerID, "owner-1")
	}

	var out struct {
		Chat struct {
			Title    string `json:"title"`
			Messages []struct {
				Content string `json:"content"`
				Role    string `json:"role"`
			} `json:"messages"`
			NextCursor string `json:"nextCursor"`
		} `json:"chat"`
	}
	if err := json.Unmarshal(env.Data, &out); err != nil {
		t.Fatalf("decode data: %v", err)
	}
	if out.Chat.Title != "a title" {
		t.Errorf("title = %q, want %q", out.Chat.Title, "a title")
	}
	if len(out.Chat.Messages) != 1 || out.Chat.Messages[0].Content != "hello" {
		t.Errorf("messages = %+v, want the head page", out.Chat.Messages)
	}
	if len(out.Chat.Messages) == 1 && out.Chat.Messages[0].Role != "USER" {
		t.Errorf("role = %q, want USER", out.Chat.Messages[0].Role)
	}
	if out.Chat.NextCursor != "cursor-1" {
		t.Errorf("nextCursor = %q, want %q", out.Chat.NextCursor, "cursor-1")
	}
}

func TestTheProbesServe(t *testing.T) {
	srv := newServer(t, testsupport.FakeDatabase{}, testsupport.StubService{})

	for _, path := range []string{"/api/v1/health", "/api/v1/ready"} {
		resp, err := srv.Client().Get(srv.URL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("GET %s status = %d, want %d", path, resp.StatusCode, http.StatusOK)
		}
	}
}

func TestNewWithEmptyDependenciesDefaultsLoggerAndTelemetry(t *testing.T) {
	engine := router.New(router.Dependencies{})

	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/health", nil))
	if recorder.Code != http.StatusOK {
		t.Errorf("GET /api/v1/health = %d, want %d with empty dependencies", recorder.Code, http.StatusOK)
	}
}
