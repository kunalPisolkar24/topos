package graph_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/users/graph"
	"github.com/kunalPisolkar24/topos/services/users/graph/model"
	"github.com/kunalPisolkar24/topos/services/users/internal/handlers/apierrors"
	"github.com/kunalPisolkar24/topos/services/users/internal/handlers/middlewares/ratelimit"
	"github.com/kunalPisolkar24/topos/services/users/internal/models"
	sessionsmodels "github.com/kunalPisolkar24/topos/services/users/internal/models/sessions"
	usersmodels "github.com/kunalPisolkar24/topos/services/users/internal/models/users"
	"github.com/kunalPisolkar24/topos/services/users/internal/platform/cache/limiter"
	"github.com/kunalPisolkar24/topos/services/users/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/users/internal/router"
	usersvc "github.com/kunalPisolkar24/topos/services/users/internal/services/users"
)

const testAPIKey = "test-api-key-0123456789"

var (
	testUserID    = uuid.MustParse("11111111-1111-1111-1111-111111111111")
	testSessionID = uuid.MustParse("22222222-2222-2222-2222-222222222222")
)

type stubUserService struct {
	user usersmodels.User
}

func (s stubUserService) GetMe(_ context.Context, id uuid.UUID) (usersmodels.User, error) {
	if id != s.user.ID {
		return usersmodels.User{}, models.ErrNotFound
	}
	return s.user, nil
}
func (s stubUserService) UpdateProfile(context.Context, uuid.UUID, usersvc.UpdateProfileInput) (usersmodels.User, error) {
	return s.user, nil
}

type stubSessionService struct {
	sessions []sessionsmodels.SessionSummary
}

func (s stubSessionService) Logout(context.Context, uuid.UUID, uuid.UUID) error { return nil }
func (s stubSessionService) ListSessions(context.Context, uuid.UUID, uuid.UUID) ([]sessionsmodels.SessionSummary, error) {
	return s.sessions, nil
}
func (s stubSessionService) RevokeSession(context.Context, uuid.UUID, uuid.UUID) error { return nil }
func (s stubSessionService) LogoutAll(context.Context, uuid.UUID) error                { return nil }
func (s stubSessionService) Cleanup(context.Context, int) (int, error)                 { return 0, nil }

type stubSessions struct{}

func (stubSessions) GetSessionByID(_ context.Context, id uuid.UUID) (sessionsmodels.SessionLookup, error) {
	return sessionsmodels.SessionLookup{Session: sessionsmodels.Session{
		ID: id, UserID: testUserID, ExpiresAt: time.Now().Add(time.Hour),
	}}, nil
}

type allowLimiter struct{}

func (allowLimiter) Consume(context.Context, string, string, int) (limiter.Decision, error) {
	return limiter.Decision{Allowed: true, Limit: 100, Remaining: 99, ResetAfter: time.Minute}, nil
}

type denyLimiter struct{}

func (denyLimiter) Consume(context.Context, string, string, int) (limiter.Decision, error) {
	return limiter.Decision{Allowed: false, Limit: 5, Remaining: 0, RetryAfter: 2 * time.Second, ResetAfter: 2 * time.Second}, nil
}

type rpcRecord struct {
	procedure string
	code      observability.RPCStatus
}

type recordingTelemetry struct {
	observability.NullTelemetry
	rpc []rpcRecord
}

func (r *recordingTelemetry) RecordRPC(procedure string, code observability.RPCStatus, _ time.Duration) {
	r.rpc = append(r.rpc, rpcRecord{procedure: procedure, code: code})
}

type gqlEnvelope struct {
	Data   json.RawMessage `json:"data"`
	Errors []struct {
		Message    string         `json:"message"`
		Extensions map[string]any `json:"extensions"`
	} `json:"errors"`
}

func (e gqlEnvelope) errCode() string {
	if len(e.Errors) == 0 {
		return ""
	}
	code, _ := e.Errors[0].Extensions["code"].(string)
	return code
}

func postGraphQL(t *testing.T, baseURL, query string, variables map[string]any, sessionID string) gqlEnvelope {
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
	req.Header.Set("x-api-key", testAPIKey)
	if sessionID != "" {
		req.Header.Set("X-Session-Id", sessionID)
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
	return env
}

func newGraphStack(t *testing.T, telemetry observability.Telemetry, limiter limiter.Limiter) string {
	t.Helper()
	users := stubUserService{
		user: usersmodels.User{
			ID:              testUserID,
			Email:           "ada@example.com",
			Username:        "ada_lovelace",
			EmailVerifiedAt: sql.NullTime{Time: time.Now(), Valid: true},
			CreatedAt:       time.Now(),
		},
	}
	sessions := stubSessionService{sessions: []sessionsmodels.SessionSummary{{ID: testSessionID}}}
	rateLimiter := ratelimit.NewRateLimiter(limiter, ratelimit.Limits{Read: 5, Write: 5}, zap.NewNop(), telemetry)
	gql := graph.NewServer(graph.NewResolver(nil, users, sessions, nil), graph.MiddlewareDeps{Sessions: stubSessions{}, RateLimiter: rateLimiter, Telemetry: telemetry})
	engine := router.New(router.Dependencies{
		GraphQL:        gql,
		Users:          users,
		SessionService: sessions,
		APIKey:         testAPIKey,
		Sessions:       stubSessions{},
		RateLimiter:    rateLimiter,
		Telemetry:      telemetry,
		Logger:         zap.NewNop(),
	})
	server := httptest.NewServer(engine)
	t.Cleanup(server.Close)
	return server.URL
}

func TestFederationServiceSDL(t *testing.T) {
	baseURL := newGraphStack(t, observability.NullTelemetry{}, denyLimiter{})

	env := postGraphQL(t, baseURL, `{ _service { sdl } }`, nil, "")
	var out struct {
		Service struct {
			SDL string `json:"sdl"`
		} `json:"_service"`
	}
	if len(env.Errors) > 0 {
		t.Fatalf("_service errors = %+v", env.Errors)
	}
	if err := json.Unmarshal(env.Data, &out); err != nil {
		t.Fatalf("decode data: %v", err)
	}
	if !strings.Contains(out.Service.SDL, "@key(fields:") || !strings.Contains(out.Service.SDL, "type User") {
		t.Fatalf("sdl missing User key:\n%s", out.Service.SDL)
	}
}

func TestEntitiesResolveUser(t *testing.T) {
	baseURL := newGraphStack(t, observability.NullTelemetry{}, denyLimiter{})
	query := `query($reps: [_Any!]!) { _entities(representations: $reps) { ... on User { id email } } }`

	env := postGraphQL(t, baseURL, query, map[string]any{
		"reps": []map[string]any{{"__typename": "User", "id": testUserID.String()}},
	}, "")
	var out struct {
		Entities []struct {
			ID    string `json:"id"`
			Email string `json:"email"`
		} `json:"_entities"`
	}
	if len(env.Errors) > 0 {
		t.Fatalf("_entities errors = %+v", env.Errors)
	}
	if err := json.Unmarshal(env.Data, &out); err != nil {
		t.Fatalf("decode data: %v", err)
	}
	if len(out.Entities) != 1 || out.Entities[0].Email != "ada@example.com" {
		t.Fatalf("_entities = %+v, want the stub user", out.Entities)
	}

	for name, id := range map[string]string{"unknown": uuid.NewString(), "malformed": "not-a-uuid"} {
		env := postGraphQL(t, baseURL, query, map[string]any{
			"reps": []map[string]any{{"__typename": "User", "id": id}},
		}, "")
		var raw struct {
			Entities []json.RawMessage `json:"_entities"`
		}
		if err := json.Unmarshal(env.Data, &raw); err != nil {
			t.Fatalf("%s: decode data: %v", name, err)
		}
		if len(raw.Entities) != 1 || string(raw.Entities[0]) != "null" {
			t.Fatalf("%s: _entities = %s, want [null]", name, raw.Entities)
		}
	}
}

func TestFieldMiddlewareRateLimitAndTelemetry(t *testing.T) {
	telemetry := &recordingTelemetry{}
	baseURL := newGraphStack(t, telemetry, denyLimiter{})

	env := postGraphQL(t, baseURL, `query { sessions { id } }`, nil, testSessionID.String())
	if env.errCode() != "RATE_LIMITED" {
		t.Fatalf("sessions code = %q, want RATE_LIMITED (errors=%+v)", env.errCode(), env.Errors)
	}
	ext := env.Errors[0].Extensions
	if ext["limit"] == nil || ext["scope"] != "read" {
		t.Fatalf("rate limit extensions = %v", ext)
	}
	found := false
	for _, rec := range telemetry.rpc {
		if rec.procedure == "Query.sessions" && rec.code == observability.RPCStatus("rate_limited") {
			found = true
		}
	}
	if !found {
		t.Fatalf("telemetry records = %+v, want Query.sessions rate_limited", telemetry.rpc)
	}
}

func TestFieldMiddlewareProtectsSessions(t *testing.T) {
	baseURL := newGraphStack(t, observability.NullTelemetry{}, denyLimiter{})

	env := postGraphQL(t, baseURL, `query { sessions { id } }`, nil, "")
	if env.errCode() != "UNAUTHENTICATED" {
		t.Fatalf("sessions without session code = %q, want UNAUTHENTICATED", env.errCode())
	}
}

func TestMeResolvesSessionUser(t *testing.T) {
	baseURL := newGraphStack(t, observability.NullTelemetry{}, allowLimiter{})

	env := postGraphQL(t, baseURL, `query { me { id username } }`, nil, testSessionID.String())
	if code := env.errCode(); code != "" {
		t.Fatalf("me errors = %q, want none", code)
	}
	var data struct {
		Me struct {
			ID       string `json:"id"`
			Username string `json:"username"`
		} `json:"me"`
	}
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatalf("decode data: %v", err)
	}
	if data.Me.ID != testUserID.String() || data.Me.Username != "ada_lovelace" {
		t.Fatalf("me data = %+v, want session user ada_lovelace", data.Me)
	}

	env = postGraphQL(t, baseURL, `query { me { id } }`, nil, "")
	if env.errCode() != "UNAUTHENTICATED" {
		t.Fatalf("me without session code = %q, want UNAUTHENTICATED", env.errCode())
	}
}

func TestNilResolversUnimplemented(t *testing.T) {
	resolver := graph.NewResolver(nil, nil, nil, nil)
	ctx := context.Background()

	if _, err := resolver.Mutation().Register(ctx, model.RegisterInput{}); !errors.Is(err, apierrors.ErrUnimplemented) {
		t.Fatalf("Register err = %v, want ErrUnimplemented", err)
	}
	if _, err := resolver.Query().Sessions(ctx); !errors.Is(err, apierrors.ErrUnimplemented) {
		t.Fatalf("Sessions err = %v, want ErrUnimplemented", err)
	}
	if _, err := resolver.Entity().FindUserByID(ctx, testUserID.String()); !errors.Is(err, apierrors.ErrUnimplemented) {
		t.Fatalf("FindUserByID err = %v, want ErrUnimplemented", err)
	}
}
