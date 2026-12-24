package router_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"

	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/limiter"
	"github.com/kunalPisolkar24/topos/services/content/tests/support"
)

type stubLimiter struct {
	err       error
	decision  limiter.Decision
	decisions []limiter.Decision
	owners    []string
	scopes    []string
	limits    []int
}

func (l *stubLimiter) Consume(_ context.Context, identity, scope string, limit int) (limiter.Decision, error) {
	l.owners = append(l.owners, identity)
	l.scopes = append(l.scopes, scope)
	l.limits = append(l.limits, limit)
	if l.err != nil {
		return limiter.Decision{}, l.err
	}
	if len(l.decisions) > 0 {
		decision := l.decisions[0]
		l.decisions = l.decisions[1:]
		return decision, nil
	}
	return l.decision, nil
}

func TestEveryFieldDrawsFromItsScope(t *testing.T) {
	stub := &stubLimiter{decision: limiter.Decision{Allowed: true}}
	srv := newServerWithLimiter(t, testsupport.FakeDatabase{}, testsupport.StubService{}, stub)

	calls := []struct {
		name  string
		query string
	}{
		{"CreateChat", `mutation { createChat(initialMessage: "hello") { id } }`},
		{"GetChat", `query { chat(id: "chat-1") { id title } }`},
		{"ListChats", `query { chats { chats { id } nextCursor } }`},
		{"GetChatHistory", `query { chatHistory(chatId: "chat-1") { messages { id } nextCursor } }`},
		{"RenameChat", `mutation { renameChat(id: "chat-1", title: "new") { id title } }`},
		{"DeleteChat", `mutation { deleteChat(id: "chat-1") }`},
		{"SaveUserMessage", `mutation { saveUserMessage(input: {chatId: "chat-1", content: "hi"}) { id } }`},
		{"SaveAssistantMessage", `mutation { saveAssistantMessage(input: {chatId: "chat-1", content: "hi"}) { id } }`},
	}
	for _, c := range calls {
		_, env := postGraphQL(t, srv.URL, c.query, nil, testAPIKey, "owner-1")
		if len(env.Errors) > 0 {
			t.Fatalf("%s: errors = %+v", c.name, env.Errors)
		}
	}

	wantScopes := []string{"create", "read", "read", "read", "write", "write", "write", "write"}
	wantLimits := []int{10, 600, 600, 600, 60, 60, 60, 60}
	if len(stub.scopes) != len(wantScopes) {
		t.Fatalf("scopes = %v, want one entry per field", stub.scopes)
	}
	for i, scope := range wantScopes {
		if stub.scopes[i] != scope {
			t.Errorf("scope %d = %q, want %q", i, stub.scopes[i], scope)
		}
		if stub.limits[i] != wantLimits[i] {
			t.Errorf("limit %d = %d, want %d", i, stub.limits[i], wantLimits[i])
		}
	}
	for i, identity := range stub.owners {
		if identity != stub.owners[0] {
			t.Errorf("identity %d = %q, want the shared owner identity %q", i, identity, stub.owners[0])
		}
		if identity == "owner-1" || !strings.HasPrefix(identity, "u:") {
			t.Errorf("identity %d = %q, want a hashed owner identity", i, identity)
		}
	}
}

func TestAnOverLimitReadIsRefused(t *testing.T) {
	stub := &stubLimiter{decision: limiter.Decision{Allowed: false, Remaining: 0, Limit: 600, RetryAfter: 42 * time.Second}}
	srv := newServerWithLimiter(t, testsupport.FakeDatabase{}, testsupport.StubService{}, stub)

	_, env := postGraphQL(t, srv.URL, `query { chat(id: "chat-1") { id } }`, nil, testAPIKey, "owner-1")
	if env.errCode() != "RATE_LIMITED" {
		t.Fatalf("code = %q, want RATE_LIMITED (errors=%+v)", env.errCode(), env.Errors)
	}
	if stub.scopes[0] != "read" || stub.limits[0] != 600 {
		t.Errorf("read call used scope %q and limit %d, want read/600", stub.scopes[0], stub.limits[0])
	}
	if len(env.Errors) == 0 || env.Errors[0].Extensions["limit"] != float64(600) {
		t.Errorf("extensions = %+v, want limit 600", env.Errors)
	}
}

func TestAnOverLimitCallIsRefused(t *testing.T) {
	limited := &stubLimiter{decision: limiter.Decision{Allowed: false, Remaining: 0, Limit: 10, RetryAfter: 42 * time.Second}}
	srv := newServerWithLimiter(t, testsupport.FakeDatabase{}, testsupport.StubService{}, limited)

	_, env := postGraphQL(t, srv.URL, `mutation { createChat(initialMessage: "hello") { id } }`, nil, testAPIKey, "owner-1")
	if env.errCode() != "RATE_LIMITED" {
		t.Fatalf("code = %q, want RATE_LIMITED", env.errCode())
	}
	if len(env.Errors) == 0 {
		t.Fatal("no graphql errors, want the refusal")
	}
	ext := env.Errors[0].Extensions
	if got := ext["retryAfterMs"]; got != float64(42000) {
		t.Errorf("retryAfterMs = %v, want 42000", got)
	}
	if got := ext["limit"]; got != float64(10) {
		t.Errorf("limit = %v, want 10", got)
	}
	if got := ext["remaining"]; got != float64(0) {
		t.Errorf("remaining = %v, want 0", got)
	}
	if got := ext["scope"]; got != "create" {
		t.Errorf("scope = %v, want create", got)
	}
}

func TestACacheFaultFailsOpen(t *testing.T) {
	limited := &stubLimiter{err: errors.New("redis: rate limit increment: connection refused")}
	core, logs := observer.New(zapcore.InfoLevel)
	srv := newServerWithLogger(t, testsupport.FakeDatabase{}, testsupport.StubService{}, limited, zap.New(core))

	_, env := postGraphQL(t, srv.URL, `mutation { createChat(initialMessage: "hello") { id } }`, nil, testAPIKey, "owner-1")
	if len(env.Errors) > 0 {
		t.Fatalf("CreateChat errors = %+v, want the fail-open call to pass", env.Errors)
	}
	entries := logs.FilterMessage("rate limit check failed open").All()
	if len(entries) != 1 {
		t.Fatalf("fail-open entries = %d, want exactly one", len(entries))
	}
	fields := entries[0].ContextMap()
	if fields["scope"] != "create" {
		t.Errorf("scope field = %v, want %q", fields["scope"], "create")
	}
	for key, value := range fields {
		if strings.Contains(key, "owner-1") || strings.Contains(fmt.Sprint(value), "owner-1") {
			t.Errorf("the log carries the raw owner id in field %q: %v", key, value)
		}
	}
}

func TestARefusalIsLoggedOncePerExhaustion(t *testing.T) {
	limited := &stubLimiter{decisions: []limiter.Decision{
		{Allowed: false, Limit: 10, RetryAfter: 42 * time.Second, ResetAfter: 20 * time.Millisecond},
		{Allowed: false, Limit: 10, RetryAfter: 41 * time.Second, ResetAfter: 19 * time.Millisecond},
		{Allowed: false, Limit: 10, RetryAfter: 42 * time.Second, ResetAfter: 20 * time.Millisecond},
	}}
	core, logs := observer.New(zapcore.InfoLevel)
	srv := newServerWithLogger(t, testsupport.FakeDatabase{}, testsupport.StubService{}, limited, zap.New(core))

	refuse := func() {
		t.Helper()
		_, env := postGraphQL(t, srv.URL, `mutation { createChat(initialMessage: "hello") { id } }`, nil, testAPIKey, "owner-1")
		if env.errCode() != "RATE_LIMITED" {
			t.Fatalf("code = %q, want RATE_LIMITED", env.errCode())
		}
	}

	refuse()
	refuse()
	if got := logs.FilterMessage("rate limit refused").Len(); got != 1 {
		t.Errorf("refusal log lines = %d, want exactly one", got)
	}
	for _, entry := range logs.FilterMessage("rate limit refused").All() {
		for key, value := range entry.ContextMap() {
			if strings.Contains(key, "owner-1") || strings.Contains(fmt.Sprint(value), "owner-1") {
				t.Errorf("the log carries the raw owner id in field %q: %v", key, value)
			}
		}
	}

	time.Sleep(30 * time.Millisecond)
	refuse()
	if got := logs.FilterMessage("rate limit refused").Len(); got != 2 {
		t.Errorf("refusal log lines = %d, want one for the fresh exhaustion", got)
	}
}

func TestAnUnauthenticatedCallIsNeverCounted(t *testing.T) {
	for name, headers := range map[string][2]string{
		"missing api key":  {"", "owner-1"},
		"missing owner id": {testAPIKey, ""},
	} {
		t.Run(name, func(t *testing.T) {
			limited := &stubLimiter{decision: limiter.Decision{Allowed: true}}
			srv := newServerWithLimiter(t, testsupport.FakeDatabase{}, testsupport.StubService{}, limited)

			_, _ = postGraphQL(t, srv.URL, `mutation { createChat(initialMessage: "hello") { id } }`, nil, headers[0], headers[1])
			if len(limited.scopes) != 0 {
				t.Errorf("counted %v, want no counted field", limited.scopes)
			}
		})
	}
}
