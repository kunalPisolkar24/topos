package handlers_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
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
func (f *fakeInvalidator) invalidateErr() error                       { return f.err }

type testStack struct {
	baseURL     string
	client      *http.Client
	store       *fakeStore
	invalidator *fakeInvalidator
}

func newStack(t *testing.T, verifier authsvc.OAuthVerifier) testStack {
	t.Helper()
	store := newFakeStore()
	authService := authsvc.NewAuthService(authsvc.Dependencies{Users: store, Sessions: store, Registrations: store, Hasher: password.New(), SessionTTL: time.Hour, Locator: geo.Null{}})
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
	defer resp.Body.Close()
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
	defer resp.Body.Close()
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
	defer resp.Body.Close()
	var out struct {
		Deleted int    `json:"deleted"`
		Code    string `json:"code"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out.Code, out.Deleted
}

const loginMutation = `mutation Login($email: String!, $password: String!) { login(email: $email, password: $password) { sessionId user { id email } } }`

func TestGraphQLAndRESTFlows(t *testing.T) {
	stack := newStack(t, fakeVerifier{})

	registered := register(t, stack, "ada@example.com")
	if registered.User.Email != "ada@example.com" || registered.SessionID == "" {
		t.Fatalf("registered = %+v", registered)
	}

	loginEnv := stack.gql(t, loginMutation, map[string]any{"email": "ada@example.com", "password": "correct-horse-1"}, "")
	var loginOut struct {
		Login authPayloadData `json:"login"`
	}
	decodeData(t, loginEnv, &loginOut)
	loginSession := loginOut.Login.SessionID

	me := stack.me(t, loginSession)
	if me.Status != http.StatusOK || me.User.Email != "ada@example.com" || strPtrValue(me.User.FirstName) != "Ada" {
		t.Fatalf("GET /me = (%d, %+v, code=%s)", me.Status, me.User, me.Code)
	}

	sessionsEnv := stack.gql(t, `query { sessions { id current } }`, nil, loginSession)
	var sessionsOut struct {
		Sessions []struct {
			ID      string `json:"id"`
			Current bool   `json:"current"`
		} `json:"sessions"`
	}
	decodeData(t, sessionsEnv, &sessionsOut)
	if len(sessionsOut.Sessions) != 2 {
		t.Fatalf("sessions = %+v, want 2 sessions", sessionsOut.Sessions)
	}
	current := 0
	for _, session := range sessionsOut.Sessions {
		if session.Current {
			current++
		}
	}
	if current != 1 {
		t.Fatalf("current sessions = %d, want exactly 1", current)
	}

	revokeEnv := stack.gql(t, `mutation Revoke($id: ID!) { revokeSession(sessionId: $id) }`,
		map[string]any{"id": registered.SessionID}, loginSession)
	var revokeOut struct {
		Revoked bool `json:"revokeSession"`
	}
	decodeData(t, revokeEnv, &revokeOut)
	if !revokeOut.Revoked {
		t.Fatal("revokeSession = false, want true")
	}

	badRevokeEnv := stack.gql(t, `mutation Revoke($id: ID!) { revokeSession(sessionId: $id) }`,
		map[string]any{"id": "not-a-uuid"}, loginSession)
	if badRevokeEnv.errCode() != "INVALID_ARGUMENT" {
		t.Fatalf("RevokeSession bad id code = %q, want INVALID_ARGUMENT", badRevokeEnv.errCode())
	}

	status, code, _ := stack.cleanup(t, 10)
	if status != http.StatusOK {
		t.Fatalf("Cleanup status = %d code=%s, want 200", status, code)
	}

	allEnv := stack.gql(t, `mutation { logoutAll }`, nil, loginSession)
	var allOut struct {
		LogoutAll bool `json:"logoutAll"`
	}
	decodeData(t, allEnv, &allOut)

	if me := stack.me(t, loginSession); me.Status != http.StatusUnauthorized || me.Code != "UNAUTHENTICATED" {
		t.Fatalf("GET /me after LogoutAll = (%d, %s), want 401 UNAUTHENTICATED", me.Status, me.Code)
	}

	logoutEnv := stack.gql(t, `mutation { logout }`, nil, registered.SessionID)
	if logoutEnv.errCode() != "UNAUTHENTICATED" {
		t.Fatalf("Logout of revoked session code = %q, want UNAUTHENTICATED", logoutEnv.errCode())
	}
}

const oauthMutation = `mutation OAuth($provider: OAuthProvider!, $idToken: String, $accessToken: String) { oauthSignIn(provider: $provider, idToken: $idToken, accessToken: $accessToken) { sessionId user { id email } } }`

func TestOAuthSignInHandler(t *testing.T) {
	profile := authmodels.OAuthProfile{
		Provider: authmodels.ProviderGoogle, ProviderAccountID: "g-1",
		Email: "grace@example.com", EmailVerified: true, FirstName: "Grace",
	}
	stack := newStack(t, fakeVerifier{profile: profile})

	env := stack.gql(t, oauthMutation, map[string]any{"provider": "GOOGLE", "idToken": "token"}, "")
	var out struct {
		OAuthSignIn authPayloadData `json:"oauthSignIn"`
	}
	decodeData(t, env, &out)
	if out.OAuthSignIn.User.Email != "grace@example.com" {
		t.Fatalf("oauth user = %+v", out.OAuthSignIn.User)
	}

	missing := stack.gql(t, oauthMutation, map[string]any{"provider": "GOOGLE"}, "")
	if missing.errCode() != "INVALID_ARGUMENT" {
		t.Fatalf("missing proof code = %q, want INVALID_ARGUMENT", missing.errCode())
	}

	unverified := profile
	unverified.EmailVerified = false
	stack2 := newStack(t, fakeVerifier{profile: unverified})
	env2 := stack2.gql(t, oauthMutation, map[string]any{"provider": "GOOGLE", "idToken": "token"}, "")
	if env2.errCode() != "FAILED_PRECONDITION" {
		t.Fatalf("unverified code = %q, want FAILED_PRECONDITION", env2.errCode())
	}
	if env2.oauthCode() != "email_unverified" {
		t.Fatalf("oauthCode = %q, want email_unverified", env2.oauthCode())
	}
}

func TestGetMeDeletedUser(t *testing.T) {
	stack := newStack(t, fakeVerifier{})
	registered := register(t, stack, "gone@example.com")

	deletedID, err := uuid.Parse(registered.User.ID)
	if err != nil {
		t.Fatalf("parse registered id: %v", err)
	}
	stack.store.mu.Lock()
	delete(stack.store.users, deletedID)
	stack.store.mu.Unlock()

	// The cached session still authenticates, but the user row is gone.
	me := stack.me(t, registered.SessionID)
	if me.Status != http.StatusNotFound || me.Code != "NOT_FOUND" {
		t.Fatalf("GET /me deleted user = (%d, %s), want 404 NOT_FOUND", me.Status, me.Code)
	}
}

func TestOAuthSignInGitHub(t *testing.T) {
	profile := authmodels.OAuthProfile{
		Provider: authmodels.ProviderGitHub, ProviderAccountID: "42",
		Email: "hub@example.com", EmailVerified: true, FirstName: "Hub",
	}
	stack := newStack(t, fakeVerifier{profile: profile})

	env := stack.gql(t, oauthMutation, map[string]any{"provider": "GITHUB", "accessToken": "tok"}, "")
	var out struct {
		OAuthSignIn authPayloadData `json:"oauthSignIn"`
	}
	decodeData(t, env, &out)
	if out.OAuthSignIn.User.Email != "hub@example.com" {
		t.Fatalf("github user = %+v", out.OAuthSignIn.User)
	}
}

func TestProfileAndLinkedAccountHandlers(t *testing.T) {
	profile := authmodels.OAuthProfile{
		Provider: authmodels.ProviderGoogle, ProviderAccountID: "google-1",
		Email: "ada@example.com", EmailVerified: true,
		FirstName: "Ada", LastName: "Lovelace", Name: "Ada Lovelace",
	}
	stack := newStack(t, fakeVerifier{profile: profile})
	registered := register(t, stack, "ada@example.com")
	sessionID := registered.SessionID

	type linkedAccount struct {
		Provider      string  `json:"provider"`
		ProviderEmail *string `json:"providerEmail"`
		ConnectedAt   string  `json:"connectedAt"`
	}
	listEnv := stack.gql(t, `query { linkedAccounts { provider providerEmail connectedAt } }`, nil, sessionID)
	var listOut struct {
		LinkedAccounts []linkedAccount `json:"linkedAccounts"`
	}
	decodeData(t, listEnv, &listOut)
	if len(listOut.LinkedAccounts) != 0 {
		t.Fatalf("linkedAccounts = %+v, want empty", listOut.LinkedAccounts)
	}

	updateEnv := stack.gql(t, `mutation Update($input: UpdateProfileInput!) { updateProfile(input: $input) { name firstName lastName username avatarUrl bio bannerUrl } }`,
		map[string]any{"input": map[string]any{
			"firstName": "Grace", "lastName": "Hopper", "username": "grace_hopper",
			"avatarUrl": "https://example.com/a.png", "bio": "compiler pioneer", "bannerUrl": "https://example.com/b.png",
		}}, sessionID)
	var updateOut struct {
		UpdateProfile userData `json:"updateProfile"`
	}
	decodeData(t, updateEnv, &updateOut)
	updated := updateOut.UpdateProfile
	if strPtrValue(updated.Name) != "Grace Hopper" || strPtrValue(updated.FirstName) != "Grace" || strPtrValue(updated.LastName) != "Hopper" ||
		updated.Username != "grace_hopper" || strPtrValue(updated.AvatarURL) != "https://example.com/a.png" ||
		strPtrValue(updated.Bio) != "compiler pioneer" || strPtrValue(updated.BannerURL) != "https://example.com/b.png" {
		t.Fatalf("updated user = %+v", updated)
	}
	if me := stack.me(t, sessionID); me.Status != http.StatusOK || strPtrValue(me.User.Name) != "Grace Hopper" {
		t.Fatalf("GET /me after updateProfile = (%d, %+v)", me.Status, me.User)
	}

	badUpdate := stack.gql(t, `mutation Update($input: UpdateProfileInput!) { updateProfile(input: $input) { id } }`,
		map[string]any{"input": map[string]any{"firstName": "", "lastName": "Hopper"}}, sessionID)
	if badUpdate.errCode() != "INVALID_ARGUMENT" {
		t.Fatalf("updateProfile empty first name code = %q, want INVALID_ARGUMENT", badUpdate.errCode())
	}

	noSessionUpdate := stack.gql(t, `mutation Update($input: UpdateProfileInput!) { updateProfile(input: $input) { id } }`,
		map[string]any{"input": map[string]any{"firstName": "Grace", "lastName": "Hopper"}}, "")
	if noSessionUpdate.errCode() != "UNAUTHENTICATED" {
		t.Fatalf("updateProfile without session code = %q, want UNAUTHENTICATED", noSessionUpdate.errCode())
	}

	linkEnv := stack.gql(t, `mutation Link($provider: OAuthProvider!, $idToken: String) { linkOAuthAccount(provider: $provider, idToken: $idToken) { provider providerEmail connectedAt } }`,
		map[string]any{"provider": "GOOGLE", "idToken": "tok"}, sessionID)
	var linkOut struct {
		LinkOAuthAccount []linkedAccount `json:"linkOAuthAccount"`
	}
	decodeData(t, linkEnv, &linkOut)
	accounts := linkOut.LinkOAuthAccount
	if len(accounts) != 1 || accounts[0].Provider != "GOOGLE" || strPtrValue(accounts[0].ProviderEmail) != "ada@example.com" || accounts[0].ConnectedAt == "" {
		t.Fatalf("linked accounts = %+v", accounts)
	}

	listEnv = stack.gql(t, `query { linkedAccounts { provider } }`, nil, sessionID)
	decodeData(t, listEnv, &listOut)
	if len(listOut.LinkedAccounts) != 1 {
		t.Fatalf("linkedAccounts after link = %+v, want 1", listOut.LinkedAccounts)
	}

	if me := stack.me(t, sessionID); me.Status != http.StatusOK || !me.User.EmailVerified {
		t.Fatalf("GET /me after link = (%d, %+v), want email verified", me.Status, me.User)
	}

	badLink := stack.gql(t, `mutation Link($provider: OAuthProvider!) { linkOAuthAccount(provider: $provider) { provider } }`,
		map[string]any{"provider": "GOOGLE"}, sessionID)
	if badLink.errCode() != "INVALID_ARGUMENT" {
		t.Fatalf("linkOAuthAccount without token code = %q, want INVALID_ARGUMENT", badLink.errCode())
	}

	noSessionLink := stack.gql(t, `mutation Link($provider: OAuthProvider!, $idToken: String) { linkOAuthAccount(provider: $provider, idToken: $idToken) { provider } }`,
		map[string]any{"provider": "GOOGLE", "idToken": "tok"}, "")
	if noSessionLink.errCode() != "UNAUTHENTICATED" {
		t.Fatalf("linkOAuthAccount without session code = %q, want UNAUTHENTICATED", noSessionLink.errCode())
	}
}

func TestLinkOAuthAccountEmailMismatch(t *testing.T) {
	profile := authmodels.OAuthProfile{
		Provider: authmodels.ProviderGoogle, ProviderAccountID: "google-1",
		Email: "other@example.com", EmailVerified: true,
	}
	stack := newStack(t, fakeVerifier{profile: profile})
	registered := register(t, stack, "ada@example.com")

	env := stack.gql(t, `mutation Link($provider: OAuthProvider!, $idToken: String) { linkOAuthAccount(provider: $provider, idToken: $idToken) { provider } }`,
		map[string]any{"provider": "GOOGLE", "idToken": "tok"}, registered.SessionID)
	if env.errCode() != "FAILED_PRECONDITION" {
		t.Fatalf("linkOAuthAccount mismatch code = %q, want FAILED_PRECONDITION", env.errCode())
	}
	if env.oauthCode() != "email_mismatch" {
		t.Fatalf("oauthCode = %q, want email_mismatch", env.oauthCode())
	}
}

func TestSessionHeaderBranches(t *testing.T) {
	stack := newStack(t, fakeVerifier{})
	registered := register(t, stack, "refresh@example.com")

	if me := stack.me(t, "not-a-uuid"); me.Status != http.StatusUnauthorized {
		t.Fatalf("GET /me malformed session status = %d, want 401", me.Status)
	}
	if me := stack.me(t, uuid.NewString()); me.Status != http.StatusUnauthorized {
		t.Fatalf("GET /me unknown session status = %d, want 401", me.Status)
	}
	if me := stack.me(t, registered.SessionID); me.Status != http.StatusOK {
		t.Fatalf("GET /me valid status = %d, want 200", me.Status)
	}
}

func TestHandlerErrorBranches(t *testing.T) {
	boom := errors.New("store down")

	t.Run("getme generic error is internal", func(t *testing.T) {
		stack := newStack(t, fakeVerifier{})
		registered := register(t, stack, "err1@example.com")
		stack.store.getUserErr = boom
		if me := stack.me(t, registered.SessionID); me.Status != http.StatusInternalServerError || me.Code != "INTERNAL" {
			t.Fatalf("GET /me error = (%d, %s), want 500 INTERNAL", me.Status, me.Code)
		}
	})

	t.Run("logout revoke error is internal", func(t *testing.T) {
		stack := newStack(t, fakeVerifier{})
		registered := register(t, stack, "err2@example.com")
		stack.store.revokeErr = boom
		env := stack.gql(t, `mutation { logout }`, nil, registered.SessionID)
		if env.errCode() != "INTERNAL" {
			t.Fatalf("logout code = %q, want INTERNAL", env.errCode())
		}
	})

	t.Run("list sessions error is internal", func(t *testing.T) {
		stack := newStack(t, fakeVerifier{})
		registered := register(t, stack, "err3@example.com")
		stack.store.listErr = boom
		env := stack.gql(t, `query { sessions { id } }`, nil, registered.SessionID)
		if env.errCode() != "INTERNAL" {
			t.Fatalf("sessions code = %q, want INTERNAL", env.errCode())
		}
	})

	t.Run("cleanup error is internal", func(t *testing.T) {
		stack := newStack(t, fakeVerifier{})
		stack.store.cleanupErr = boom
		status, code, _ := stack.cleanup(t, 5)
		if status != http.StatusInternalServerError || code != "INTERNAL" {
			t.Fatalf("Cleanup error = (%d, %s), want 500 INTERNAL", status, code)
		}
	})
}

func TestHandlerServiceErrorBranches(t *testing.T) {
	boom := errors.New("store down")

	t.Run("revoke session failure is internal", func(t *testing.T) {
		stack := newStack(t, fakeVerifier{})
		registered := register(t, stack, "reverr@example.com")
		stack.store.revokeErr = boom
		env := stack.gql(t, `mutation Revoke($id: ID!) { revokeSession(sessionId: $id) }`,
			map[string]any{"id": registered.SessionID}, registered.SessionID)
		if env.errCode() != "INTERNAL" {
			t.Fatalf("revokeSession code = %q, want INTERNAL", env.errCode())
		}
	})
}

func TestLogoutInvalidatorFailureStillSucceeds(t *testing.T) {
	stack := newStack(t, fakeVerifier{})
	registered := register(t, stack, "inv@example.com")
	stack.invalidator.err = errors.New("cache down")

	env := stack.gql(t, `mutation { logoutAll }`, nil, registered.SessionID)
	var out struct {
		LogoutAll bool `json:"logoutAll"`
	}
	decodeData(t, env, &out)
	if !out.LogoutAll {
		t.Fatal("logoutAll = false, want true despite failing invalidator")
	}
}

func TestUserHandlerRemainingErrorBranches(t *testing.T) {
	boom := errors.New("store down")

	t.Run("logout all failure is internal", func(t *testing.T) {
		stack := newStack(t, fakeVerifier{})
		registered := register(t, stack, "logoutall-err@example.com")
		stack.store.revokeAllErr = boom
		env := stack.gql(t, `mutation { logoutAll }`, nil, registered.SessionID)
		if env.errCode() != "INTERNAL" {
			t.Fatalf("logoutAll code = %q, want INTERNAL", env.errCode())
		}
	})

	t.Run("update profile for deleted user is not found", func(t *testing.T) {
		stack := newStack(t, fakeVerifier{})
		registered := register(t, stack, "upd-err@example.com")
		userID, err := uuid.Parse(registered.User.ID)
		if err != nil {
			t.Fatalf("parse user id: %v", err)
		}
		stack.store.mu.Lock()
		delete(stack.store.users, userID)
		delete(stack.store.byEmail, registered.User.Email)
		stack.store.mu.Unlock()
		env := stack.gql(t, `mutation Update($input: UpdateProfileInput!) { updateProfile(input: $input) { id } }`,
			map[string]any{"input": map[string]any{"firstName": "New", "lastName": "Name"}}, registered.SessionID)
		if env.errCode() != "NOT_FOUND" {
			t.Fatalf("updateProfile code = %q, want NOT_FOUND", env.errCode())
		}
	})

	t.Run("list linked accounts failure is internal", func(t *testing.T) {
		stack := newStack(t, fakeVerifier{})
		registered := register(t, stack, "linked-err@example.com")
		stack.store.listIdentErr = boom
		env := stack.gql(t, `query { linkedAccounts { provider } }`, nil, registered.SessionID)
		if env.errCode() != "INTERNAL" {
			t.Fatalf("linkedAccounts code = %q, want INTERNAL", env.errCode())
		}
	})
}

var _ = strings.TrimSpace
