package handlers_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/graph"
	activity "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/activity"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
	sessionsmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/sessions"
	usersmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/users"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/auth/password"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/geo"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	authrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/auth"
	sessionsrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/sessions"
	usersrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/users"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/router"
	authsvc "github.com/kunalPisolkar24/detectAI/services/users/internal/services/auth"
	sessionsvc "github.com/kunalPisolkar24/detectAI/services/users/internal/services/sessions"
	usersvc "github.com/kunalPisolkar24/detectAI/services/users/internal/services/users"
)

const testAPIKey = "users-inbound-key-16"

type fakeStore struct {
	mu           sync.Mutex
	getUserErr   error
	revokeErr    error
	revokeAllErr error
	listErr      error
	listIdentErr error
	cleanupErr   error
	users        map[uuid.UUID]usersmodels.User
	byEmail      map[string]uuid.UUID
	sessions     map[uuid.UUID]sessionsmodels.Session
	identities   map[string]authmodels.Identity
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		users:      map[uuid.UUID]usersmodels.User{},
		byEmail:    map[string]uuid.UUID{},
		sessions:   map[uuid.UUID]sessionsmodels.Session{},
		identities: map[string]authmodels.Identity{},
	}
}

func (f *fakeStore) storeUser(user usersmodels.User) {
	f.users[user.ID] = user
	f.byEmail[user.Email] = user.ID
}

func (f *fakeStore) GetUserByID(_ context.Context, id uuid.UUID) (usersmodels.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.getUserErr != nil {
		return usersmodels.User{}, f.getUserErr
	}
	user, ok := f.users[id]
	if !ok {
		return usersmodels.User{}, models.ErrNotFound
	}
	return user, nil
}

func (f *fakeStore) GetUserByEmail(_ context.Context, email string) (usersmodels.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	id, ok := f.byEmail[email]
	if !ok {
		return usersmodels.User{}, models.ErrNotFound
	}
	return f.users[id], nil
}

func (f *fakeStore) GetCredentialsByEmail(_ context.Context, email string) (usersmodels.Credentials, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	id, ok := f.byEmail[email]
	if !ok {
		return usersmodels.Credentials{}, models.ErrNotFound
	}
	user := f.users[id]
	return usersmodels.Credentials{UserID: user.ID, PasswordHash: user.PasswordHash.String}, nil
}

func (f *fakeStore) GetUserByUsername(_ context.Context, username string) (usersmodels.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, user := range f.users {
		if user.Username == username {
			return user, nil
		}
	}
	return usersmodels.User{}, models.ErrNotFound
}

func (f *fakeStore) UpdateUserProfile(_ context.Context, in usersrepo.UpdateUserProfileInput) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	user, ok := f.users[in.ID]
	if !ok {
		return models.ErrNotFound
	}
	if in.Username != "" {
		user.Username = in.Username
	}
	if in.Name != "" {
		user.Name = sql.NullString{String: in.Name, Valid: true}
	}
	if in.FirstName != "" {
		user.FirstName = sql.NullString{String: in.FirstName, Valid: true}
	}
	if in.LastName != "" {
		user.LastName = sql.NullString{String: in.LastName, Valid: true}
	}
	if in.AvatarURL != "" {
		user.AvatarURL = sql.NullString{String: in.AvatarURL, Valid: true}
	}
	if in.Bio != "" {
		user.Bio = sql.NullString{String: in.Bio, Valid: true}
	}
	if in.BannerURL != "" {
		user.BannerURL = sql.NullString{String: in.BannerURL, Valid: true}
	}
	f.users[in.ID] = user
	return nil
}

func (f *fakeStore) SetEmailVerified(_ context.Context, id uuid.UUID, at time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	user, ok := f.users[id]
	if !ok {
		return models.ErrNotFound
	}
	user.EmailVerifiedAt = sql.NullTime{Time: at, Valid: true}
	f.users[id] = user
	return nil
}

func (f *fakeStore) RegisterUser(_ context.Context, user usersmodels.User, session sessionsmodels.Session, _ uuid.UUID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, exists := f.byEmail[user.Email]; exists {
		return models.ErrConflict
	}
	f.storeUser(user)
	f.sessions[session.ID] = session
	return nil
}

func (f *fakeStore) RegisterOAuthUser(_ context.Context, in authrepo.RegisterOAuthUserInput) error {
	user, session, identityID, provider, accountID := in.User, in.Session, in.IdentityID, in.Provider, in.ProviderAccountID
	f.mu.Lock()
	defer f.mu.Unlock()
	f.storeUser(user)
	f.sessions[session.ID] = session
	f.identities[string(provider)+"|"+accountID] = authmodels.Identity{
		ID: identityID, UserID: user.ID, Provider: provider, ProviderAccountID: accountID,
		ProviderEmail: sql.NullString{String: user.Email, Valid: true},
	}
	return nil
}

func (f *fakeStore) CreateSession(_ context.Context, session sessionsmodels.Session) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sessions[session.ID] = session
	return nil
}

func (f *fakeStore) GetSessionByID(_ context.Context, id uuid.UUID) (sessionsmodels.SessionLookup, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	session, ok := f.sessions[id]
	if !ok {
		return sessionsmodels.SessionLookup{}, models.ErrNotFound
	}
	return sessionsmodels.SessionLookup{Session: session}, nil
}

func (f *fakeStore) TouchSession(_ context.Context, in sessionsrepo.TouchSessionInput) (bool, error) {
	id, seenAt, expiresAt := in.ID, in.SeenAt, in.ExpiresAt
	f.mu.Lock()
	defer f.mu.Unlock()
	session, ok := f.sessions[id]
	if !ok {
		return false, nil
	}
	session.LastSeenAt = seenAt
	session.ExpiresAt = expiresAt
	f.sessions[id] = session
	return true, nil
}

func (f *fakeStore) ListSessionsForUser(_ context.Context, userID, _ uuid.UUID) ([]sessionsmodels.SessionSummary, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.listErr != nil {
		return nil, f.listErr
	}
	var out []sessionsmodels.SessionSummary
	for _, session := range f.sessions {
		if session.UserID == userID {
			out = append(out, sessionsmodels.SessionSummary{ID: session.ID, ExpiresAt: session.ExpiresAt, LastSeenAt: session.LastSeenAt, CreatedAt: session.CreatedAt})
		}
	}
	return out, nil
}

func (f *fakeStore) RevokeSession(_ context.Context, id, _ uuid.UUID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.revokeErr != nil {
		return f.revokeErr
	}
	session, ok := f.sessions[id]
	if !ok {
		return models.ErrNotFound
	}
	session.RevokedAt = sql.NullTime{Time: time.Now(), Valid: true}
	f.sessions[id] = session
	return nil
}

func (f *fakeStore) RevokeAllSessionsForUser(_ context.Context, userID uuid.UUID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.revokeAllErr != nil {
		return f.revokeAllErr
	}
	for id, session := range f.sessions {
		if session.UserID == userID {
			session.RevokedAt = sql.NullTime{Time: time.Now(), Valid: true}
			f.sessions[id] = session
		}
	}
	return nil
}

func (f *fakeStore) CleanupExpiredSessions(_ context.Context, _ int) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.cleanupErr != nil {
		return 0, f.cleanupErr
	}
	deleted := 0
	for id, session := range f.sessions {
		if !session.ExpiresAt.After(time.Now()) {
			delete(f.sessions, id)
			deleted++
		}
	}
	return deleted, nil
}

func (f *fakeStore) CreateAuthIdentity(_ context.Context, identity authmodels.Identity) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	key := string(identity.Provider) + "|" + identity.ProviderAccountID
	if _, exists := f.identities[key]; exists {
		return models.ErrConflict
	}
	f.identities[key] = identity
	return nil
}

func (f *fakeStore) GetAuthIdentity(_ context.Context, provider authmodels.Provider, accountID string) (authmodels.Identity, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	identity, ok := f.identities[string(provider)+"|"+accountID]
	if !ok {
		return authmodels.Identity{}, models.ErrNotFound
	}
	return identity, nil
}

func (f *fakeStore) ListAuthIdentitiesForUser(_ context.Context, userID uuid.UUID) ([]authmodels.Identity, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.listIdentErr != nil {
		return nil, f.listIdentErr
	}
	var out []authmodels.Identity
	for _, identity := range f.identities {
		if identity.UserID == userID {
			out = append(out, identity)
		}
	}
	return out, nil
}

type fakeVerifier struct {
	profile authmodels.OAuthProfile
	err     error
}

func (f fakeVerifier) Verify(context.Context, authmodels.Provider, string) (authmodels.OAuthProfile, error) {
	return f.profile, f.err
}

type fakeInvalidator struct{ err error }

func (f fakeInvalidator) Invalidate(context.Context, uuid.UUID) error { return f.err }

type testStack struct {
	baseURL     string
	client      *http.Client
	store       *fakeStore
	invalidator *fakeInvalidator
}

func newStack(t *testing.T, verifier authsvc.OAuthVerifier) testStack {
	t.Helper()
	store := newFakeStore()
	authService := authsvc.NewAuthService(authsvc.Dependencies{Users: store, Sessions: store, Registrations: store, Hasher: password.NewWithParams(password.DefaultParams), SessionTTL: time.Hour, Locator: geo.Null{}})
	oauthService := authsvc.NewOAuthService(authsvc.OAuthDependencies{Users: store, Identities: store, Sessions: store, Registrations: store, Verifier: verifier, SessionTTL: time.Hour, Locator: geo.Null{}})
	invalidator := &fakeInvalidator{}
	userService := usersvc.NewUserService(usersvc.UserDependencies{Users: store})
	sessionService := sessionsvc.NewSessionService(sessionsvc.SessionDependencies{Sessions: store, Cache: invalidator})

	toucher := activity.New(activity.Dependencies{Touch: store, Logger: zap.NewNop(), SessionTTL: time.Hour, SessionMaxLifetime: 2 * time.Hour})
	gql := graph.NewServer(graph.NewResolver(authService, userService, sessionService, oauthService), graph.MiddlewareDeps{Sessions: store, Activity: toucher, Telemetry: observability.NullTelemetry{}})
	engine := router.New(router.Dependencies{
		GraphQL:        gql,
		Users:          userService,
		SessionService: sessionService,
		APIKey:         testAPIKey,
		Sessions:       store,
		Activity:       toucher,
		Telemetry:      observability.NullTelemetry{},
		Logger:         zap.NewNop(),
	})
	server := httptest.NewServer(engine)
	t.Cleanup(server.Close)

	return testStack{baseURL: server.URL, client: server.Client(), store: store, invalidator: invalidator}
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

func (e gqlEnvelope) oauthCode() string {
	if len(e.Errors) == 0 {
		return ""
	}
	code, _ := e.Errors[0].Extensions["oauthCode"].(string)
	return code
}

func (s testStack) gql(t *testing.T, query string, variables map[string]any, sessionID string) gqlEnvelope {
	t.Helper()
	body, err := json.Marshal(map[string]any{"query": query, "variables": variables})
	if err != nil {
		t.Fatalf("marshal graphql request: %v", err)
	}
	req, err := http.NewRequest(http.MethodPost, s.baseURL+"/graphql", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("new graphql request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", testAPIKey)
	if sessionID != "" {
		req.Header.Set("X-Session-Id", sessionID)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		t.Fatalf("graphql request: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	var env gqlEnvelope
	if err := json.NewDecoder(resp.Body).Decode(&env); err != nil {
		t.Fatalf("decode graphql response: %v (status %d)", err, resp.StatusCode)
	}
	return env
}

type userData struct {
	ID            string  `json:"id"`
	Email         string  `json:"email"`
	Username      string  `json:"username"`
	Name          *string `json:"name"`
	FirstName     *string `json:"firstName"`
	LastName      *string `json:"lastName"`
	AvatarURL     *string `json:"avatarUrl"`
	Bio           *string `json:"bio"`
	BannerURL     *string `json:"bannerUrl"`
	EmailVerified bool    `json:"emailVerified"`
	CreatedAt     string  `json:"createdAt"`
}

type authPayloadData struct {
	SessionID string   `json:"sessionId"`
	User      userData `json:"user"`
}

func decodeData[T any](t *testing.T, env gqlEnvelope, out *T) {
	t.Helper()
	if len(env.Errors) > 0 {
		t.Fatalf("graphql errors = %+v, want success", env.Errors)
	}
	if err := json.Unmarshal(env.Data, out); err != nil {
		t.Fatalf("decode graphql data: %v", err)
	}
}

func strPtrValue(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

const registerMutation = `mutation Register($input: RegisterInput!) { register(input: $input) { sessionId user { id email firstName } } }`

func register(t *testing.T, stack testStack, email string) authPayloadData {
	t.Helper()
	env := stack.gql(t, registerMutation, map[string]any{
		"input": map[string]any{"email": email, "password": "correct-horse-1", "username": "ada_lovelace", "firstName": "Ada", "lastName": "Lovelace"},
	}, "")
	var out struct {
		Register authPayloadData `json:"register"`
	}
	decodeData(t, env, &out)
	return out.Register
}

type meResult struct {
	Status int
	User   userData
	Code   string
}

func (s testStack) me(t *testing.T, sessionID string) meResult {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, s.baseURL+"/api/v1/me", nil)
	if err != nil {
		t.Fatalf("new me request: %v", err)
	}
	req.Header.Set("x-api-key", testAPIKey)
	if sessionID != "" {
		req.Header.Set("X-Session-Id", sessionID)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		t.Fatalf("me request: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	result := meResult{Status: resp.StatusCode}
	if resp.StatusCode == http.StatusOK {
		if err := json.NewDecoder(resp.Body).Decode(&result.User); err != nil {
			t.Fatalf("decode me response: %v", err)
		}
		return result
	}
	var body struct {
		Code string `json:"code"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&body)
	result.Code = body.Code
	return result
}

func (s testStack) cleanup(t *testing.T, batchLimit int) (int, string, int) {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"batch_limit": batchLimit})
	req, err := http.NewRequest(http.MethodPost, s.baseURL+"/api/v1/sessions/cleanup", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("new cleanup request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", testAPIKey)
	resp, err := s.client.Do(req)
	if err != nil {
		t.Fatalf("cleanup request: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	var out struct {
		Deleted int    `json:"deleted"`
		Code    string `json:"code"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out.Code, out.Deleted
}

const loginMutation = `mutation Login($email: String!, $password: String!) { login(email: $email, password: $password) { sessionId user { id email } } }`
