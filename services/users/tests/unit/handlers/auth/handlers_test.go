package auth_test

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	authhandlers "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/interceptors/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
	usagemodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/usage"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/auth/password"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/geo"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	authrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/auth"
	authsvc "github.com/kunalPisolkar24/detectAI/services/users/internal/services/auth"
	usageservice "github.com/kunalPisolkar24/detectAI/services/users/internal/services/usage"
	authv1 "github.com/kunalPisolkar24/detectAI/services/users/proto/users/auth"
	authconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/auth/usersv1connect"
	userv1 "github.com/kunalPisolkar24/detectAI/services/users/proto/users/user"
	userconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/user/usersv1connect"
)

type fakeStore struct {
	mu           sync.Mutex
	getUserErr   error
	revokeErr    error
	revokeAllErr error
	listErr      error
	listIdentErr error
	cleanupErr   error
	users        map[uuid.UUID]authmodels.User
	byEmail      map[string]uuid.UUID
	sessions     map[uuid.UUID]authmodels.Session
	identities   map[string]authmodels.Identity
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		users:      map[uuid.UUID]authmodels.User{},
		byEmail:    map[string]uuid.UUID{},
		sessions:   map[uuid.UUID]authmodels.Session{},
		identities: map[string]authmodels.Identity{},
	}
}

func (f *fakeStore) storeUser(user authmodels.User) {
	f.users[user.ID] = user
	f.byEmail[user.Email] = user.ID
}

func (f *fakeStore) GetUserByID(_ context.Context, id uuid.UUID) (authmodels.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.getUserErr != nil {
		return authmodels.User{}, f.getUserErr
	}
	user, ok := f.users[id]
	if !ok {
		return authmodels.User{}, models.ErrNotFound
	}
	return user, nil
}

func (f *fakeStore) GetUserByEmail(_ context.Context, email string) (authmodels.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	id, ok := f.byEmail[email]
	if !ok {
		return authmodels.User{}, models.ErrNotFound
	}
	return f.users[id], nil
}

func (f *fakeStore) GetCredentialsByEmail(_ context.Context, email string) (authmodels.Credentials, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	id, ok := f.byEmail[email]
	if !ok {
		return authmodels.Credentials{}, models.ErrNotFound
	}
	user := f.users[id]
	return authmodels.Credentials{UserID: user.ID, PasswordHash: user.PasswordHash.String}, nil
}

func (f *fakeStore) UpdateUserProfile(_ context.Context, id uuid.UUID, name, firstName, lastName, image string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	user, ok := f.users[id]
	if !ok {
		return models.ErrNotFound
	}
	user.Name = sql.NullString{String: name, Valid: name != ""}
	user.FirstName = sql.NullString{String: firstName, Valid: firstName != ""}
	user.LastName = sql.NullString{String: lastName, Valid: lastName != ""}
	user.Image = sql.NullString{String: image, Valid: image != ""}
	f.users[id] = user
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

func (f *fakeStore) RegisterUser(_ context.Context, user authmodels.User, session authmodels.Session, _ uuid.UUID) error {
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

func (f *fakeStore) CreateSession(_ context.Context, session authmodels.Session) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sessions[session.ID] = session
	return nil
}

func (f *fakeStore) GetSessionByID(_ context.Context, id uuid.UUID) (authmodels.SessionLookup, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	session, ok := f.sessions[id]
	if !ok {
		return authmodels.SessionLookup{}, models.ErrNotFound
	}
	return authmodels.SessionLookup{Session: session}, nil
}

func (f *fakeStore) TouchSession(_ context.Context, in authrepo.TouchSessionInput) (bool, error) {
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

func (f *fakeStore) ListSessionsForUser(_ context.Context, userID, _ uuid.UUID) ([]authmodels.SessionSummary, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.listErr != nil {
		return nil, f.listErr
	}
	var out []authmodels.SessionSummary
	for _, session := range f.sessions {
		if session.UserID == userID {
			out = append(out, authmodels.SessionSummary{ID: session.ID, ExpiresAt: session.ExpiresAt, LastSeenAt: session.LastSeenAt, CreatedAt: session.CreatedAt})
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
	auth        authconnect.AuthServiceClient
	users       userconnect.UserServiceClient
	store       *fakeStore
	invalidator *fakeInvalidator
}

func newStackWithUsage(t *testing.T, usage *usageservice.Service) testStack {
	return newStackInternal(t, fakeVerifier{}, usage)
}

func newStack(t *testing.T, verifier authsvc.OAuthVerifier) testStack {
	return newStackInternal(t, verifier, nil)
}

func newStackInternal(t *testing.T, verifier authsvc.OAuthVerifier, usageOverride *usageservice.Service) testStack {
	t.Helper()
	store := newFakeStore()
	authService := authsvc.NewAuthService(authsvc.Dependencies{Users: store, Sessions: store, Hasher: password.New(), SessionTTL: time.Hour, Locator: geo.Null{}})
	oauthService := authsvc.NewOAuthService(authsvc.OAuthDependencies{Users: store, Identities: store, Sessions: store, Verifier: verifier, SessionTTL: time.Hour, Locator: geo.Null{}})
	invalidator := &fakeInvalidator{}
	userService := authsvc.NewUserService(authsvc.UserDependencies{Users: store, Sessions: store, Cache: invalidator})

	interceptors := connect.WithInterceptors(
		auth.NewAPIKeyInterceptor(testAPIKey, observability.NullTelemetry{}),
		auth.NewUserAuthInterceptor(store, observability.NullTelemetry{}),
	)
	mux := http.NewServeMux()
	authPath, authHandler := authconnect.NewAuthServiceHandler(authhandlers.NewAuth(authhandlers.Dependencies{Auth: authService, OAuth: oauthService}), interceptors)
	mux.Handle(authPath, authHandler)
	userPath, userHandler := userconnect.NewUserServiceHandler(authhandlers.NewUser(authhandlers.UserDependencies{Users: userService, Usage: usageOverride, OAuth: oauthService}), interceptors)
	mux.Handle(userPath, userHandler)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	return testStack{
		auth:        authconnect.NewAuthServiceClient(server.Client(), server.URL),
		users:       userconnect.NewUserServiceClient(server.Client(), server.URL),
		store:       store,
		invalidator: invalidator,
	}
}

func register(t *testing.T, stack testStack, email string) *authv1.AuthSession {
	t.Helper()
	req := connect.NewRequest(&authv1.RegisterRequest{Email: email, Password: "correct-horse-1", FirstName: "Ada", LastName: "Lovelace"})
	req.Header().Set("x-api-key", testAPIKey)
	resp, err := stack.auth.Register(context.Background(), req)
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	return resp.Msg
}

func sessionReq[T any](req *connect.Request[T], sessionID string) *connect.Request[T] {
	req.Header().Set("x-api-key", testAPIKey)
	req.Header().Set("X-Session-Id", sessionID)
	return req
}

func TestAuthHandlerFlows(t *testing.T) {
	stack := newStack(t, fakeVerifier{})
	ctx := context.Background()

	registered := register(t, stack, "ada@example.com")
	if registered.GetUser().GetEmail() != "ada@example.com" || registered.GetSessionId() == "" {
		t.Fatalf("registered = %+v", registered)
	}

	loginReq := connect.NewRequest(&authv1.LoginRequest{Email: "ada@example.com", Password: "correct-horse-1"})
	loginReq.Header().Set("x-api-key", testAPIKey)
	loginResp, err := stack.auth.Login(ctx, loginReq)
	if err != nil {
		t.Fatalf("Login: %v", err)
	}

	meReq := sessionReq(connect.NewRequest(&userv1.GetMeRequest{}), loginResp.Msg.GetSessionId())
	meResp, err := stack.users.GetMe(ctx, meReq)
	if err != nil || meResp.Msg.GetEmail() != "ada@example.com" || meResp.Msg.GetFirstName() != "Ada" {
		t.Fatalf("GetMe = (%+v, %v)", meResp.Msg, err)
	}

	sessionsResp, err := stack.users.ListSessions(ctx, sessionReq(connect.NewRequest(&userv1.ListSessionsRequest{}), loginResp.Msg.GetSessionId()))
	if err != nil || len(sessionsResp.Msg.GetSessions()) != 2 {
		t.Fatalf("ListSessions = (%+v, %v), want 2 sessions", sessionsResp.Msg, err)
	}
	current := 0
	for _, session := range sessionsResp.Msg.GetSessions() {
		if session.GetCurrent() {
			current++
		}
	}
	if current != 1 {
		t.Fatalf("current sessions = %d, want exactly 1", current)
	}

	revokeReq := sessionReq(connect.NewRequest(&userv1.RevokeSessionRequest{SessionId: registered.GetSessionId()}), loginResp.Msg.GetSessionId())
	if _, err := stack.users.RevokeSession(ctx, revokeReq); err != nil {
		t.Fatalf("RevokeSession: %v", err)
	}

	badRevoke := sessionReq(connect.NewRequest(&userv1.RevokeSessionRequest{SessionId: "not-a-uuid"}), loginResp.Msg.GetSessionId())
	if _, err := stack.users.RevokeSession(ctx, badRevoke); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("RevokeSession bad id error = %v, want invalid_argument", err)
	}

	cleanupReq := connect.NewRequest(&userv1.CleanupRequest{BatchLimit: 10})
	cleanupReq.Header().Set("x-api-key", testAPIKey)
	if _, err := stack.users.Cleanup(ctx, cleanupReq); err != nil {
		t.Fatalf("Cleanup: %v (%v)", err, connect.CodeOf(err))
	}

	allReq := sessionReq(connect.NewRequest(&userv1.LogoutAllRequest{}), loginResp.Msg.GetSessionId())
	if _, err := stack.users.LogoutAll(ctx, allReq); err != nil {
		t.Fatalf("LogoutAll: %v", err)
	}
	if _, err := stack.users.GetMe(ctx, meReq); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("GetMe after LogoutAll error = %v, want unauthenticated", err)
	}

	logoutReq := sessionReq(connect.NewRequest(&userv1.LogoutRequest{}), registered.GetSessionId())
	if _, err := stack.users.Logout(ctx, logoutReq); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("Logout of revoked session error = %v, want unauthenticated (already revoked by LogoutAll)", err)
	}
}

func TestOAuthSignInHandler(t *testing.T) {
	profile := authmodels.OAuthProfile{
		Provider: authmodels.ProviderGoogle, ProviderAccountID: "g-1",
		Email: "grace@example.com", EmailVerified: true, FirstName: "Grace",
	}
	stack := newStack(t, fakeVerifier{profile: profile})
	ctx := context.Background()

	req := connect.NewRequest(&userv1.OAuthSignInRequest{Provider: userv1.OAuthProvider_OAUTH_PROVIDER_GOOGLE, Proof: &userv1.OAuthSignInRequest_IdToken{IdToken: "token"}})
	req.Header().Set("x-api-key", testAPIKey)
	resp, err := stack.auth.OAuthSignIn(ctx, req)
	if err != nil {
		t.Fatalf("OAuthSignIn: %v", err)
	}
	if resp.Msg.GetUser().GetEmail() != "grace@example.com" {
		t.Fatalf("oauth user = %+v", resp.Msg.GetUser())
	}

	missingProof := connect.NewRequest(&userv1.OAuthSignInRequest{Provider: userv1.OAuthProvider_OAUTH_PROVIDER_GOOGLE})
	missingProof.Header().Set("x-api-key", testAPIKey)
	if _, err := stack.auth.OAuthSignIn(ctx, missingProof); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("missing proof error = %v, want invalid_argument", err)
	}

	unverified := profile
	unverified.EmailVerified = false
	stack2 := newStack(t, fakeVerifier{profile: unverified})
	req2 := connect.NewRequest(&userv1.OAuthSignInRequest{Provider: userv1.OAuthProvider_OAUTH_PROVIDER_GOOGLE, Proof: &userv1.OAuthSignInRequest_IdToken{IdToken: "token"}})
	req2.Header().Set("x-api-key", testAPIKey)
	_, err = stack2.auth.OAuthSignIn(ctx, req2)
	if connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Fatalf("unverified error = %v, want failed_precondition", err)
	}
	var connectErr *connect.Error
	if errors.As(err, &connectErr) && connectErr.Meta().Get("oauth-error") != "email_unverified" {
		t.Fatalf("oauth-error meta = %q, want email_unverified", connectErr.Meta().Get("oauth-error"))
	}
}

func TestNilAuthServiceUnimplemented(t *testing.T) {
	handler := authhandlers.NewAuth(authhandlers.Dependencies{Auth: nil, OAuth: nil})
	req := connect.NewRequest(&authv1.RegisterRequest{Email: "a@x.io", Password: "pw"})
	if _, err := handler.Register(context.Background(), req); connect.CodeOf(err) != connect.CodeUnimplemented {
		t.Fatalf("Register error = %v, want unimplemented", err)
	}
	if _, err := handler.Login(context.Background(), connect.NewRequest(&authv1.LoginRequest{})); connect.CodeOf(err) != connect.CodeUnimplemented {
		t.Fatalf("Login error = %v, want unimplemented", err)
	}
	githubReq := connect.NewRequest(&userv1.OAuthSignInRequest{Provider: userv1.OAuthProvider_OAUTH_PROVIDER_GITHUB, Proof: &userv1.OAuthSignInRequest_AccessToken{AccessToken: "tok"}})
	if _, err := handler.OAuthSignIn(context.Background(), githubReq); connect.CodeOf(err) != connect.CodeUnimplemented {
		t.Fatalf("OAuthSignIn error = %v, want unimplemented", err)
	}
}

func TestNilUserServiceUnimplemented(t *testing.T) {
	handler := authhandlers.NewUser(authhandlers.UserDependencies{Users: nil, Usage: nil, OAuth: nil})
	ctx := context.Background()
	if _, err := handler.GetUsage(ctx, connect.NewRequest(&userv1.GetUsageRequest{})); connect.CodeOf(err) != connect.CodeUnimplemented {
		t.Fatalf("GetUsage error = %v, want unimplemented", err)
	}
	if _, err := handler.GetMe(ctx, connect.NewRequest(&userv1.GetMeRequest{})); connect.CodeOf(err) != connect.CodeUnimplemented {
		t.Fatalf("GetMe error = %v, want unimplemented", err)
	}
	if _, err := handler.Logout(ctx, connect.NewRequest(&userv1.LogoutRequest{})); connect.CodeOf(err) != connect.CodeUnimplemented {
		t.Fatalf("Logout error = %v, want unimplemented", err)
	}
	if _, err := handler.LogoutAll(ctx, connect.NewRequest(&userv1.LogoutAllRequest{})); connect.CodeOf(err) != connect.CodeUnimplemented {
		t.Fatalf("LogoutAll error = %v, want unimplemented", err)
	}
	if _, err := handler.ListSessions(ctx, connect.NewRequest(&userv1.ListSessionsRequest{})); connect.CodeOf(err) != connect.CodeUnimplemented {
		t.Fatalf("ListSessions error = %v, want unimplemented", err)
	}
	if _, err := handler.RevokeSession(ctx, connect.NewRequest(&userv1.RevokeSessionRequest{})); connect.CodeOf(err) != connect.CodeUnimplemented {
		t.Fatalf("RevokeSession error = %v, want unimplemented", err)
	}
	if _, err := handler.Cleanup(ctx, connect.NewRequest(&userv1.CleanupRequest{})); connect.CodeOf(err) != connect.CodeUnimplemented {
		t.Fatalf("Cleanup error = %v, want unimplemented", err)
	}
	if _, err := handler.UpdateProfile(ctx, connect.NewRequest(&userv1.UpdateProfileRequest{})); connect.CodeOf(err) != connect.CodeUnimplemented {
		t.Fatalf("UpdateProfile error = %v, want unimplemented", err)
	}
	if _, err := handler.ListLinkedAccounts(ctx, connect.NewRequest(&userv1.ListLinkedAccountsRequest{})); connect.CodeOf(err) != connect.CodeUnimplemented {
		t.Fatalf("ListLinkedAccounts error = %v, want unimplemented", err)
	}
	if _, err := handler.LinkOAuthAccount(ctx, connect.NewRequest(&userv1.LinkOAuthAccountRequest{})); connect.CodeOf(err) != connect.CodeUnimplemented {
		t.Fatalf("LinkOAuthAccount error = %v, want unimplemented", err)
	}
}

func TestGetMeDeletedUser(t *testing.T) {
	stack := newStack(t, fakeVerifier{})
	ctx := context.Background()
	registered := register(t, stack, "gone@example.com")

	deletedID, err := uuid.Parse(registered.GetUser().GetId())
	if err != nil {
		t.Fatalf("parse registered id: %v", err)
	}
	stack.store.mu.Lock()
	delete(stack.store.users, deletedID)
	stack.store.mu.Unlock()

	// The cached session still authenticates, but the user row is gone.
	meReq := sessionReq(connect.NewRequest(&userv1.GetMeRequest{}), registered.GetSessionId())
	if _, err := stack.users.GetMe(ctx, meReq); connect.CodeOf(err) != connect.CodeNotFound {
		t.Fatalf("GetMe deleted user error = %v, want not_found", err)
	}
}

func TestOAuthSignInGitHubAndInvalidProvider(t *testing.T) {
	ctx := context.Background()
	profile := authmodels.OAuthProfile{
		Provider: authmodels.ProviderGitHub, ProviderAccountID: "42",
		Email: "hub@example.com", EmailVerified: true, FirstName: "Hub",
	}
	stack := newStack(t, fakeVerifier{profile: profile})

	req := connect.NewRequest(&userv1.OAuthSignInRequest{Provider: userv1.OAuthProvider_OAUTH_PROVIDER_GITHUB, Proof: &userv1.OAuthSignInRequest_AccessToken{AccessToken: "tok"}})
	req.Header().Set("x-api-key", testAPIKey)
	resp, err := stack.auth.OAuthSignIn(ctx, req)
	if err != nil {
		t.Fatalf("OAuthSignIn github: %v", err)
	}
	if resp.Msg.GetUser().GetEmail() != "hub@example.com" {
		t.Fatalf("github user = %+v", resp.Msg.GetUser())
	}

	bad := connect.NewRequest(&userv1.OAuthSignInRequest{Provider: userv1.OAuthProvider_OAUTH_PROVIDER_UNSPECIFIED})
	bad.Header().Set("x-api-key", testAPIKey)
	if _, err := stack.auth.OAuthSignIn(ctx, bad); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("unspecified provider error = %v, want invalid_argument", err)
	}
}

func TestProfileAndLinkedAccountHandlers(t *testing.T) {
	ctx := context.Background()
	profile := authmodels.OAuthProfile{
		Provider: authmodels.ProviderGoogle, ProviderAccountID: "google-1",
		Email: "ada@example.com", EmailVerified: true,
		FirstName: "Ada", LastName: "Lovelace", Name: "Ada Lovelace",
	}
	stack := newStack(t, fakeVerifier{profile: profile})
	registered := register(t, stack, "ada@example.com")
	sessionID := registered.GetSessionId()

	listReq := sessionReq(connect.NewRequest(&userv1.ListLinkedAccountsRequest{}), sessionID)
	listed, err := stack.users.ListLinkedAccounts(ctx, listReq)
	if err != nil || len(listed.Msg.GetAccounts()) != 0 {
		t.Fatalf("ListLinkedAccounts = (%+v, %v), want empty", listed.Msg, err)
	}

	updateReq := sessionReq(connect.NewRequest(&userv1.UpdateProfileRequest{FirstName: "Grace", LastName: "Hopper"}), sessionID)
	updated, err := stack.users.UpdateProfile(ctx, updateReq)
	if err != nil {
		t.Fatalf("UpdateProfile: %v", err)
	}
	if updated.Msg.GetName() != "Grace Hopper" || updated.Msg.GetFirstName() != "Grace" || updated.Msg.GetLastName() != "Hopper" {
		t.Fatalf("updated user = %+v", updated.Msg)
	}
	meResp, err := stack.users.GetMe(ctx, sessionReq(connect.NewRequest(&userv1.GetMeRequest{}), sessionID))
	if err != nil || meResp.Msg.GetName() != "Grace Hopper" {
		t.Fatalf("GetMe after UpdateProfile = (%+v, %v)", meResp.Msg, err)
	}

	badUpdate := sessionReq(connect.NewRequest(&userv1.UpdateProfileRequest{FirstName: "", LastName: "Hopper"}), sessionID)
	if _, err := stack.users.UpdateProfile(ctx, badUpdate); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("UpdateProfile empty first name error = %v, want invalid_argument", err)
	}

	noSessionUpdate := connect.NewRequest(&userv1.UpdateProfileRequest{FirstName: "Grace", LastName: "Hopper"})
	noSessionUpdate.Header().Set("x-api-key", testAPIKey)
	if _, err := stack.users.UpdateProfile(ctx, noSessionUpdate); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("UpdateProfile without session error = %v, want unauthenticated", err)
	}

	linkReq := sessionReq(connect.NewRequest(&userv1.LinkOAuthAccountRequest{
		Provider: userv1.OAuthProvider_OAUTH_PROVIDER_GOOGLE,
		Proof:    &userv1.LinkOAuthAccountRequest_IdToken{IdToken: "tok"},
	}), sessionID)
	linkedResp, err := stack.users.LinkOAuthAccount(ctx, linkReq)
	if err != nil {
		t.Fatalf("LinkOAuthAccount: %v", err)
	}
	accounts := linkedResp.Msg.GetAccounts()
	if len(accounts) != 1 || accounts[0].GetProvider() != userv1.OAuthProvider_OAUTH_PROVIDER_GOOGLE || accounts[0].GetProviderEmail() != "ada@example.com" || accounts[0].GetConnectedAt() == nil {
		t.Fatalf("linked accounts = %+v", accounts)
	}

	listed, err = stack.users.ListLinkedAccounts(ctx, sessionReq(connect.NewRequest(&userv1.ListLinkedAccountsRequest{}), sessionID))
	if err != nil || len(listed.Msg.GetAccounts()) != 1 {
		t.Fatalf("ListLinkedAccounts after link = (%+v, %v), want 1", listed.Msg, err)
	}

	meResp, err = stack.users.GetMe(ctx, sessionReq(connect.NewRequest(&userv1.GetMeRequest{}), sessionID))
	if err != nil || !meResp.Msg.GetEmailVerified() {
		t.Fatalf("GetMe after link = (%+v, %v), want email verified", meResp.Msg, err)
	}

	badLink := sessionReq(connect.NewRequest(&userv1.LinkOAuthAccountRequest{
		Provider: userv1.OAuthProvider_OAUTH_PROVIDER_GOOGLE,
	}), sessionID)
	if _, err := stack.users.LinkOAuthAccount(ctx, badLink); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("LinkOAuthAccount without token error = %v, want invalid_argument", err)
	}

	noSessionLink := connect.NewRequest(&userv1.LinkOAuthAccountRequest{
		Provider: userv1.OAuthProvider_OAUTH_PROVIDER_GOOGLE,
		Proof:    &userv1.LinkOAuthAccountRequest_IdToken{IdToken: "tok"},
	})
	noSessionLink.Header().Set("x-api-key", testAPIKey)
	if _, err := stack.users.LinkOAuthAccount(ctx, noSessionLink); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("LinkOAuthAccount without session error = %v, want unauthenticated", err)
	}
}

func TestLinkOAuthAccountEmailMismatch(t *testing.T) {
	ctx := context.Background()
	profile := authmodels.OAuthProfile{
		Provider: authmodels.ProviderGoogle, ProviderAccountID: "google-1",
		Email: "other@example.com", EmailVerified: true,
	}
	stack := newStack(t, fakeVerifier{profile: profile})
	registered := register(t, stack, "ada@example.com")

	linkReq := sessionReq(connect.NewRequest(&userv1.LinkOAuthAccountRequest{
		Provider: userv1.OAuthProvider_OAUTH_PROVIDER_GOOGLE,
		Proof:    &userv1.LinkOAuthAccountRequest_IdToken{IdToken: "tok"},
	}), registered.GetSessionId())
	_, err := stack.users.LinkOAuthAccount(ctx, linkReq)
	if connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Fatalf("LinkOAuthAccount mismatch error = %v, want failed_precondition", err)
	}
	var connectErr *connect.Error
	if !errors.As(err, &connectErr) || connectErr.Meta().Get("oauth-error") != "email_mismatch" {
		t.Fatalf("LinkOAuthAccount mismatch meta = %v, want oauth-error email_mismatch", err)
	}
}

func TestSessionHeaderBranches(t *testing.T) {
	stack := newStack(t, fakeVerifier{})
	ctx := context.Background()
	registered := register(t, stack, "refresh@example.com")

	bad := sessionReq(connect.NewRequest(&userv1.GetMeRequest{}), "not-a-uuid")
	if _, err := stack.users.GetMe(ctx, bad); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("GetMe malformed session header error = %v, want unauthenticated", err)
	}

	unknown := sessionReq(connect.NewRequest(&userv1.GetMeRequest{}), uuid.NewString())
	if _, err := stack.users.GetMe(ctx, unknown); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("GetMe unknown session error = %v, want unauthenticated", err)
	}

	ok := sessionReq(connect.NewRequest(&userv1.GetMeRequest{}), registered.GetSessionId())
	if _, err := stack.users.GetMe(ctx, ok); err != nil {
		t.Fatalf("GetMe valid: %v", err)
	}
}

func TestHandlerErrorBranches(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("store down")

	t.Run("getme generic error is internal", func(t *testing.T) {
		stack := newStack(t, fakeVerifier{})
		registered := register(t, stack, "err1@example.com")
		stack.store.getUserErr = boom
		req := sessionReq(connect.NewRequest(&userv1.GetMeRequest{}), registered.GetSessionId())
		if _, err := stack.users.GetMe(ctx, req); connect.CodeOf(err) != connect.CodeInternal {
			t.Fatalf("GetMe error = %v, want internal", err)
		}
	})

	t.Run("logout revoke error is internal", func(t *testing.T) {
		stack := newStack(t, fakeVerifier{})
		registered := register(t, stack, "err2@example.com")
		stack.store.revokeErr = boom
		req := sessionReq(connect.NewRequest(&userv1.LogoutRequest{}), registered.GetSessionId())
		if _, err := stack.users.Logout(ctx, req); connect.CodeOf(err) != connect.CodeInternal {
			t.Fatalf("Logout error = %v, want internal", err)
		}
	})

	t.Run("list sessions error is internal", func(t *testing.T) {
		stack := newStack(t, fakeVerifier{})
		registered := register(t, stack, "err3@example.com")
		stack.store.listErr = boom
		req := sessionReq(connect.NewRequest(&userv1.ListSessionsRequest{}), registered.GetSessionId())
		if _, err := stack.users.ListSessions(ctx, req); connect.CodeOf(err) != connect.CodeInternal {
			t.Fatalf("ListSessions error = %v, want internal", err)
		}
	})

	t.Run("cleanup error is internal", func(t *testing.T) {
		stack := newStack(t, fakeVerifier{})
		stack.store.cleanupErr = boom
		req := connect.NewRequest(&userv1.CleanupRequest{BatchLimit: 5})
		req.Header().Set("x-api-key", testAPIKey)
		if _, err := stack.users.Cleanup(ctx, req); connect.CodeOf(err) != connect.CodeInternal {
			t.Fatalf("Cleanup error = %v, want internal", err)
		}
	})

}

func TestHandlerServiceErrorBranches(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("store down")

	t.Run("revoke session failure is internal", func(t *testing.T) {
		stack := newStack(t, fakeVerifier{})
		registered := register(t, stack, "reverr@example.com")
		stack.store.revokeErr = boom
		req := sessionReq(connect.NewRequest(&userv1.RevokeSessionRequest{SessionId: registered.GetSessionId()}), registered.GetSessionId())
		if _, err := stack.users.RevokeSession(ctx, req); connect.CodeOf(err) != connect.CodeInternal {
			t.Fatalf("RevokeSession error = %v, want internal", err)
		}
	})

	t.Run("getusage counter failure is internal", func(t *testing.T) {
		failing := &failingCounter{err: boom}
		usageSvc := usageservice.NewService(usageservice.Dependencies{Counter: failing, Subscriptions: fakeSubscriptions{}, DailyLimit: 100, Telemetry: observability.NullTelemetry{}, Environment: "production"})
		stack := newStackWithUsage(t, usageSvc)
		registered := register(t, stack, "usageerr@example.com")
		req := sessionReq(connect.NewRequest(&userv1.GetUsageRequest{}), registered.GetSessionId())
		if _, err := stack.users.GetUsage(ctx, req); connect.CodeOf(err) != connect.CodeInternal {
			t.Fatalf("GetUsage error = %v, want internal", err)
		}
	})
}

type failingCounter struct{ err error }

func (f failingCounter) GetUsage(context.Context, uuid.UUID, time.Time, int) (usagemodels.Usage, error) {
	return usagemodels.Usage{}, f.err
}

func (f failingCounter) ConsumeUsage(context.Context, uuid.UUID, time.Time, int) (usagemodels.UsageDecision, error) {
	return usagemodels.UsageDecision{}, f.err
}

func TestLogoutInvalidatorFailureStillSucceeds(t *testing.T) {
	stack := newStack(t, fakeVerifier{})
	registered := register(t, stack, "inv@example.com")
	stack.invalidator.err = errors.New("cache down")

	req := sessionReq(connect.NewRequest(&userv1.LogoutAllRequest{}), registered.GetSessionId())
	if _, err := stack.users.LogoutAll(context.Background(), req); err != nil {
		t.Fatalf("LogoutAll with failing invalidator: %v", err)
	}
}

func TestUserHandlerDirectUnauthenticatedBranches(t *testing.T) {
	store := newFakeStore()
	usageSvc := usageservice.NewService(usageservice.Dependencies{Counter: fakeCounter{}, Subscriptions: fakeSubscriptions{}, DailyLimit: 100, Telemetry: observability.NullTelemetry{}, Environment: "production"})
	handler := authhandlers.NewUser(authhandlers.UserDependencies{Users: authsvc.NewUserService(authsvc.UserDependencies{Users: store, Sessions: store, Cache: fakeInvalidator{}}), Usage: usageSvc, OAuth: nil})
	ctx := context.Background()

	if _, err := handler.GetMe(ctx, connect.NewRequest(&userv1.GetMeRequest{})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("GetMe error = %v, want unauthenticated", err)
	}
	if _, err := handler.Logout(ctx, connect.NewRequest(&userv1.LogoutRequest{})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("Logout error = %v, want unauthenticated", err)
	}
	if _, err := handler.LogoutAll(ctx, connect.NewRequest(&userv1.LogoutAllRequest{})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("LogoutAll error = %v, want unauthenticated", err)
	}
	if _, err := handler.ListSessions(ctx, connect.NewRequest(&userv1.ListSessionsRequest{})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("ListSessions error = %v, want unauthenticated", err)
	}
	if _, err := handler.RevokeSession(ctx, connect.NewRequest(&userv1.RevokeSessionRequest{SessionId: uuid.NewString()})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("RevokeSession error = %v, want unauthenticated", err)
	}
	if _, err := handler.GetUsage(ctx, connect.NewRequest(&userv1.GetUsageRequest{})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("GetUsage error = %v, want unauthenticated", err)
	}
}

func TestUserHandlerRemainingErrorBranches(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("store down")

	t.Run("logout all failure is internal", func(t *testing.T) {
		stack := newStack(t, fakeVerifier{})
		registered := register(t, stack, "logoutall-err@example.com")
		stack.store.revokeAllErr = boom
		req := sessionReq(connect.NewRequest(&userv1.LogoutAllRequest{}), registered.GetSessionId())
		if _, err := stack.users.LogoutAll(ctx, req); connect.CodeOf(err) != connect.CodeInternal {
			t.Fatalf("LogoutAll error = %v, want internal", err)
		}
	})

	t.Run("update profile for deleted user is not found", func(t *testing.T) {
		stack := newStack(t, fakeVerifier{})
		registered := register(t, stack, "upd-err@example.com")
		userID, err := uuid.Parse(registered.GetUser().GetId())
		if err != nil {
			t.Fatalf("parse user id: %v", err)
		}
		stack.store.mu.Lock()
		delete(stack.store.users, userID)
		delete(stack.store.byEmail, registered.GetUser().GetEmail())
		stack.store.mu.Unlock()
		req := sessionReq(connect.NewRequest(&userv1.UpdateProfileRequest{FirstName: "New", LastName: "Name"}), registered.GetSessionId())
		if _, err := stack.users.UpdateProfile(ctx, req); connect.CodeOf(err) != connect.CodeNotFound {
			t.Fatalf("UpdateProfile error = %v, want not_found", err)
		}
	})

	t.Run("list linked accounts failure is internal", func(t *testing.T) {
		stack := newStack(t, fakeVerifier{})
		registered := register(t, stack, "linked-err@example.com")
		stack.store.listIdentErr = boom
		req := sessionReq(connect.NewRequest(&userv1.ListLinkedAccountsRequest{}), registered.GetSessionId())
		if _, err := stack.users.ListLinkedAccounts(ctx, req); connect.CodeOf(err) != connect.CodeInternal {
			t.Fatalf("ListLinkedAccounts error = %v, want internal", err)
		}
	})

	t.Run("link without credential is invalid argument", func(t *testing.T) {
		stack := newStack(t, fakeVerifier{})
		registered := register(t, stack, "link-err@example.com")
		req := sessionReq(connect.NewRequest(&userv1.LinkOAuthAccountRequest{
			Provider: userv1.OAuthProvider_OAUTH_PROVIDER_GOOGLE,
		}), registered.GetSessionId())
		if _, err := stack.users.LinkOAuthAccount(ctx, req); connect.CodeOf(err) != connect.CodeInvalidArgument {
			t.Fatalf("LinkOAuthAccount error = %v, want invalid_argument", err)
		}
	})

	t.Run("nil oauth service is unimplemented", func(t *testing.T) {
		store := newFakeStore()
		handler := authhandlers.NewUser(authhandlers.UserDependencies{Users: authsvc.NewUserService(authsvc.UserDependencies{Users: store, Sessions: store, Cache: fakeInvalidator{}}), OAuth: nil})
		if _, err := handler.ListLinkedAccounts(ctx, connect.NewRequest(&userv1.ListLinkedAccountsRequest{})); connect.CodeOf(err) != connect.CodeUnimplemented {
			t.Fatalf("ListLinkedAccounts error = %v, want unimplemented", err)
		}
	})
}
