package auth_test

import (
	"context"
	"database/sql"
	"errors"
	"net/netip"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
	sessionsmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/sessions"
	usersmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/users"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/auth/password"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/geo"
	authrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/auth"
	sessionsrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/sessions"
	usersrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/users"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
	authsvc "github.com/kunalPisolkar24/detectAI/services/users/internal/services/auth"
	sessionsvc "github.com/kunalPisolkar24/detectAI/services/users/internal/services/sessions"
	usersvc "github.com/kunalPisolkar24/detectAI/services/users/internal/services/users"
)

type fakeStore struct {
	mu                sync.Mutex
	createSessionErr  error
	setVerifiedErr    error
	getUserErr        error
	getSessionErr     error
	users             map[uuid.UUID]usersmodels.User
	byEmail           map[string]uuid.UUID
	sessions          map[uuid.UUID]sessionsmodels.Session
	identities        map[string]authmodels.Identity
	registerErr       error
	credErr           error
	createIdentErr    error
	getIdentErr       error
	listIdentErr      error
	getByEmailErr     error
	oauthConflictOnce bool
	updateProfileErr  error
	lastCurrentID     uuid.UUID
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		users:      map[uuid.UUID]usersmodels.User{},
		byEmail:    map[string]uuid.UUID{},
		sessions:   map[uuid.UUID]sessionsmodels.Session{},
		identities: map[string]authmodels.Identity{},
	}
}

func identityKey(provider authmodels.Provider, account string) string {
	return string(provider) + "|" + account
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
	if f.getByEmailErr != nil {
		return usersmodels.User{}, f.getByEmailErr
	}
	id, ok := f.byEmail[email]
	if !ok {
		return usersmodels.User{}, models.ErrNotFound
	}
	return f.users[id], nil
}

func (f *fakeStore) GetCredentialsByEmail(_ context.Context, email string) (usersmodels.Credentials, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.credErr != nil {
		return usersmodels.Credentials{}, f.credErr
	}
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
	if f.updateProfileErr != nil {
		return f.updateProfileErr
	}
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
	if f.setVerifiedErr != nil {
		return f.setVerifiedErr
	}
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
	if f.registerErr != nil {
		return f.registerErr
	}
	if _, exists := f.byEmail[user.Email]; exists {
		return models.ErrConflict
	}
	f.users[user.ID] = user
	f.byEmail[user.Email] = user.ID
	f.sessions[session.ID] = session
	return nil
}

func (f *fakeStore) RegisterOAuthUser(_ context.Context, in authrepo.RegisterOAuthUserInput) error {
	user, session, identityID, provider, accountID := in.User, in.Session, in.IdentityID, in.Provider, in.ProviderAccountID
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.oauthConflictOnce {
		f.oauthConflictOnce = false
		f.identities[identityKey(provider, accountID)] = authmodels.Identity{
			ID: identityID, UserID: user.ID, Provider: provider, ProviderAccountID: accountID,
			ProviderEmail: sql.NullString{String: user.Email, Valid: true},
		}
		f.users[user.ID] = user
		f.byEmail[user.Email] = user.ID
		return models.ErrConflict
	}
	if f.registerErr != nil {
		return f.registerErr
	}
	f.users[user.ID] = user
	f.byEmail[user.Email] = user.ID
	f.sessions[session.ID] = session
	f.identities[identityKey(provider, accountID)] = authmodels.Identity{
		ID: identityID, UserID: user.ID, Provider: provider, ProviderAccountID: accountID,
		ProviderEmail: sql.NullString{String: user.Email, Valid: true},
	}
	return nil
}

func (f *fakeStore) CreateSession(_ context.Context, session sessionsmodels.Session) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.createSessionErr != nil {
		return f.createSessionErr
	}
	f.sessions[session.ID] = session
	return nil
}

func (f *fakeStore) GetSessionByID(_ context.Context, id uuid.UUID) (sessionsmodels.SessionLookup, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.getSessionErr != nil {
		return sessionsmodels.SessionLookup{}, f.getSessionErr
	}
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

func (f *fakeStore) ListSessionsForUser(_ context.Context, userID, currentID uuid.UUID) ([]sessionsmodels.SessionSummary, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lastCurrentID = currentID
	var out []sessionsmodels.SessionSummary
	for _, session := range f.sessions {
		if session.UserID == userID {
			out = append(out, sessionsmodels.SessionSummary{ID: session.ID, ExpiresAt: session.ExpiresAt})
		}
	}
	return out, nil
}

func (f *fakeStore) RevokeSession(_ context.Context, id, _ uuid.UUID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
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
	if f.createIdentErr != nil {
		return f.createIdentErr
	}
	key := identityKey(identity.Provider, identity.ProviderAccountID)
	if _, exists := f.identities[key]; exists {
		return models.ErrConflict
	}
	for _, existing := range f.identities {
		if existing.UserID == identity.UserID && existing.Provider == identity.Provider {
			return models.ErrConflict
		}
	}
	f.identities[key] = identity
	return nil
}

func (f *fakeStore) GetAuthIdentity(_ context.Context, provider authmodels.Provider, accountID string) (authmodels.Identity, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.getIdentErr != nil {
		return authmodels.Identity{}, f.getIdentErr
	}
	identity, ok := f.identities[identityKey(provider, accountID)]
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

type fakeInvalidator struct{ calls int }

func (f *fakeInvalidator) Invalidate(context.Context, uuid.UUID) error { f.calls++; return nil }

type fakeVerifier struct {
	profile authmodels.OAuthProfile
	err     error
}

func (f fakeVerifier) Verify(context.Context, authmodels.Provider, string) (authmodels.OAuthProfile, error) {
	return f.profile, f.err
}

func newServices(t *testing.T, store *fakeStore) (authsvc.AuthService, usersvc.UserService, sessionsvc.SessionService) {
	t.Helper()
	authService := authsvc.NewAuthService(authsvc.Dependencies{Users: store, Sessions: store, Registrations: store, Hasher: password.NewWithParams(password.DefaultParams), SessionTTL: time.Hour, Locator: geo.Null{}})
	userService := usersvc.NewUserService(usersvc.UserDependencies{Users: store})
	sessionService := sessionsvc.NewSessionService(sessionsvc.SessionDependencies{Sessions: store, Cache: &fakeInvalidator{}})
	return authService, userService, sessionService
}

func clientInfo() sessionsmodels.ClientInfo {
	return sessionsmodels.ClientInfo{DeviceType: "desktop"}
}

func TestRegisterAndLogin(t *testing.T) {
	store := newFakeStore()
	authService, _, _ := newServices(t, store)
	ctx := context.Background()

	session, err := authService.Register(ctx, authsvc.RegisterInput{Email: "  Ada@Example.COM ", Password: "correct-horse-1", Username: "Ada_Lovelace", FirstName: "Ada", LastName: "Lovelace", Client: clientInfo()})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if session.User.Email != "ada@example.com" || session.User.Username != "ada_lovelace" || session.User.PasswordHash.Valid {
		t.Fatalf("session user = %+v, want normalized email/username and cleared hash", session.User)
	}

	if _, err := authService.Register(ctx, authsvc.RegisterInput{Email: "ada@example.com", Password: "correct-horse-1", Username: "ada_lovelace", FirstName: "", LastName: "", Client: clientInfo()}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("duplicate Register error = %v, want ErrConflict", err)
	}

	login, err := authService.Login(ctx, authsvc.LoginInput{Email: "ada@example.com", Password: "correct-horse-1", Client: clientInfo()})
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if login.SessionID == session.SessionID {
		t.Fatal("Login returned the registration session id")
	}
}

func TestRegisterValidation(t *testing.T) {
	store := newFakeStore()
	authService, _, _ := newServices(t, store)
	ctx := context.Background()

	cases := []struct {
		name     string
		email    string
		password string
	}{
		{"empty email", "", "password-123"},
		{"empty password", "a@example.com", ""},
		{"overlong password", "a@example.com", strings.Repeat("a", password.MaxPasswordBytes+1)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := authService.Register(ctx, authsvc.RegisterInput{Email: tc.email, Password: tc.password, Username: "ada_lovelace", FirstName: "", LastName: "", Client: clientInfo()}); !errors.Is(err, services.ErrInvalidInput) {
				t.Fatalf("Register error = %v, want ErrInvalidInput", err)
			}
		})
	}

	for _, username := range []string{"", "ab", "bad-name!", strings.Repeat("a", 31)} {
		if _, err := authService.Register(ctx, authsvc.RegisterInput{Email: "a@example.com", Password: "password-123", Username: username, Client: clientInfo()}); !errors.Is(err, services.ErrInvalidInput) {
			t.Fatalf("Register username %q error = %v, want ErrInvalidInput", username, err)
		}
	}
}

func TestLoginFailures(t *testing.T) {
	store := newFakeStore()
	authService, _, _ := newServices(t, store)
	ctx := context.Background()

	if _, err := authService.Register(ctx, authsvc.RegisterInput{Email: "ada@example.com", Password: "correct-horse-1", Username: "ada_lovelace", FirstName: "", LastName: "", Client: clientInfo()}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	cases := []struct {
		name     string
		email    string
		password string
	}{
		{"unknown email", "nobody@example.com", "correct-horse-1"},
		{"wrong password", "ada@example.com", "wrong-password"},
		{"empty password", "ada@example.com", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := authService.Login(ctx, authsvc.LoginInput{Email: tc.email, Password: tc.password, Client: clientInfo()}); !errors.Is(err, services.ErrInvalidCredentials) {
				t.Fatalf("Login error = %v, want ErrInvalidCredentials", err)
			}
		})
	}

	// OAuth-only user (no password hash) cannot log in with a password.
	store.mu.Lock()
	for id, user := range store.users {
		user.PasswordHash = sql.NullString{}
		store.users[id] = user
	}
	store.mu.Unlock()
	if _, err := authService.Login(ctx, authsvc.LoginInput{Email: "ada@example.com", Password: "correct-horse-1", Client: clientInfo()}); !errors.Is(err, services.ErrInvalidCredentials) {
		t.Fatalf("passwordless Login error = %v, want ErrInvalidCredentials", err)
	}
}

func TestRegisterSessionValidityAndLogoutRevocation(t *testing.T) {
	store := newFakeStore()
	authService, _, sessionService := newServices(t, store)
	ctx := context.Background()

	registered, err := authService.Register(ctx, authsvc.RegisterInput{Email: "ada@example.com", Password: "correct-horse-1", Username: "ada_lovelace", FirstName: "", LastName: "", Client: clientInfo()})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}

	stored := store.sessions[registered.SessionID]
	if stored.RevokedAt.Valid {
		t.Fatal("fresh session is revoked")
	}
	if !stored.ExpiresAt.After(time.Now()) {
		t.Fatalf("fresh session expiry = %v, want future (session TTL not applied)", stored.ExpiresAt)
	}
	lookup, err := store.GetSessionByID(ctx, registered.SessionID)
	if err != nil || lookup.Session.UserID != registered.User.ID {
		t.Fatalf("GetSessionByID = (%+v, %v)", lookup, err)
	}
	if _, err := store.GetSessionByID(ctx, uuid.New()); err == nil {
		t.Fatal("GetSessionByID for unknown session succeeded, want error")
	}

	if err := sessionService.Logout(ctx, registered.User.ID, registered.SessionID); err != nil {
		t.Fatalf("Logout: %v", err)
	}
	if stored := store.sessions[registered.SessionID]; !stored.RevokedAt.Valid {
		t.Fatal("session not revoked after Logout")
	}
}

func TestUserServiceFlows(t *testing.T) {
	store := newFakeStore()
	authService, userService, sessionService := newServices(t, store)
	ctx := context.Background()

	registered, err := authService.Register(ctx, authsvc.RegisterInput{Email: "ada@example.com", Password: "correct-horse-1", Username: "ada_lovelace", FirstName: "", LastName: "", Client: clientInfo()})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	userID := registered.User.ID

	me, err := userService.GetMe(ctx, userID)
	if err != nil || me.Email != "ada@example.com" {
		t.Fatalf("GetMe = (%+v, %v)", me, err)
	}

	sessions, err := sessionService.ListSessions(ctx, userID, registered.SessionID)
	if err != nil || len(sessions) != 1 {
		t.Fatalf("ListSessions = (%+v, %v), want 1", sessions, err)
	}
	if store.lastCurrentID != registered.SessionID {
		t.Fatalf("ListSessions currentID = %v, want %v", store.lastCurrentID, registered.SessionID)
	}

	if _, err := sessionService.Cleanup(ctx, 0); !errors.Is(err, services.ErrInvalidInput) {
		t.Fatalf("Cleanup(0) error = %v, want ErrInvalidInput", err)
	}
	if _, err := sessionService.Cleanup(ctx, 10001); !errors.Is(err, services.ErrInvalidInput) {
		t.Fatalf("Cleanup(10001) error = %v, want ErrInvalidInput", err)
	}
	if deleted, err := sessionService.Cleanup(ctx, 10); err != nil || deleted != 0 {
		t.Fatalf("Cleanup = (%d, %v), want 0 live sessions deleted", deleted, err)
	}

	if err := sessionService.LogoutAll(ctx, userID); err != nil {
		t.Fatalf("LogoutAll: %v", err)
	}
	if stored := store.sessions[registered.SessionID]; !stored.RevokedAt.Valid {
		t.Fatal("session not revoked after LogoutAll")
	}
}

func TestOAuthSignInFlows(t *testing.T) {
	ctx := context.Background()
	profile := authmodels.OAuthProfile{
		Provider: authmodels.ProviderGoogle, ProviderAccountID: "google-1",
		Email: "Grace@Example.com", EmailVerified: true,
		FirstName: "Grace", LastName: "Hopper", Name: "Grace Hopper",
	}

	newOAuth := func(t *testing.T, store *fakeStore, verifier fakeVerifier) authsvc.OAuthService {
		t.Helper()
		return authsvc.NewOAuthService(authsvc.OAuthDependencies{Users: store, Identities: store, Sessions: store, Registrations: store, Verifier: verifier, SessionTTL: time.Hour, Locator: geo.Null{}})
	}

	t.Run("registers a new user", func(t *testing.T) {
		store := newFakeStore()
		svc := newOAuth(t, store, fakeVerifier{profile: profile})
		session, err := svc.SignIn(ctx, authsvc.SignInInput{Provider: authmodels.ProviderGoogle, Credential: "token", Client: clientInfo()})
		if err != nil {
			t.Fatalf("SignIn: %v", err)
		}
		if session.User.Email != "grace@example.com" || session.User.Username != "grace" || !session.User.EmailVerifiedAt.Valid {
			t.Fatalf("session user = %+v, want derived username grace", session.User)
		}
		if _, ok := store.identities["google|google-1"]; !ok {
			t.Fatal("identity was not stored")
		}
	})

	t.Run("derived username skips a taken handle", func(t *testing.T) {
		store := newFakeStore()
		authService, _, _ := newServices(t, store)
		if _, err := authService.Register(ctx, authsvc.RegisterInput{Email: "other@example.com", Password: "correct-horse-1", Username: "grace", Client: clientInfo()}); err != nil {
			t.Fatalf("Register: %v", err)
		}
		svc := newOAuth(t, store, fakeVerifier{profile: profile})
		session, err := svc.SignIn(ctx, authsvc.SignInInput{Provider: authmodels.ProviderGoogle, Credential: "token", Client: clientInfo()})
		if err != nil {
			t.Fatalf("SignIn: %v", err)
		}
		if session.User.Username != "grace_1" {
			t.Fatalf("session username = %q, want grace_1", session.User.Username)
		}
	})

	t.Run("returning linked user", func(t *testing.T) {
		store := newFakeStore()
		svc := newOAuth(t, store, fakeVerifier{profile: profile})
		if _, err := svc.SignIn(ctx, authsvc.SignInInput{Provider: authmodels.ProviderGoogle, Credential: "token", Client: clientInfo()}); err != nil {
			t.Fatalf("first SignIn: %v", err)
		}
		usersBefore := len(store.users)
		session, err := svc.SignIn(ctx, authsvc.SignInInput{Provider: authmodels.ProviderGoogle, Credential: "token", Client: clientInfo()})
		if err != nil {
			t.Fatalf("second SignIn: %v", err)
		}
		if len(store.users) != usersBefore {
			t.Fatalf("second SignIn created a duplicate user: %d -> %d", usersBefore, len(store.users))
		}
		_ = session
	})

	t.Run("links by email and verifies it", func(t *testing.T) {
		store := newFakeStore()
		authService, _, _ := newServices(t, store)
		if _, err := authService.Register(ctx, authsvc.RegisterInput{Email: "grace@example.com", Password: "correct-horse-1", Username: "grace_hopper", FirstName: "", LastName: "", Client: clientInfo()}); err != nil {
			t.Fatalf("Register: %v", err)
		}
		svc := newOAuth(t, store, fakeVerifier{profile: profile})
		session, err := svc.SignIn(ctx, authsvc.SignInInput{Provider: authmodels.ProviderGoogle, Credential: "token", Client: clientInfo()})
		if err != nil {
			t.Fatalf("SignIn link: %v", err)
		}
		if !session.User.EmailVerifiedAt.Valid {
			t.Fatal("linked user email was not marked verified")
		}
		if _, ok := store.identities["google|google-1"]; !ok {
			t.Fatal("identity was not linked")
		}
	})

	t.Run("provider linked conflict", func(t *testing.T) {
		store := newFakeStore()
		authService, _, _ := newServices(t, store)
		if _, err := authService.Register(ctx, authsvc.RegisterInput{Email: "grace@example.com", Password: "correct-horse-1", Username: "grace_hopper", FirstName: "", LastName: "", Client: clientInfo()}); err != nil {
			t.Fatalf("Register: %v", err)
		}
		store.createIdentErr = models.ErrConflict
		svc := newOAuth(t, store, fakeVerifier{profile: profile})
		if _, err := svc.SignIn(ctx, authsvc.SignInInput{Provider: authmodels.ProviderGoogle, Credential: "token", Client: clientInfo()}); !errors.Is(err, services.ErrOAuthProviderLinked) {
			t.Fatalf("SignIn error = %v, want ErrOAuthProviderLinked", err)
		}
	})

	t.Run("registration race falls back to identity", func(t *testing.T) {
		store := newFakeStore()
		store.oauthConflictOnce = true
		svc := newOAuth(t, store, fakeVerifier{profile: profile})
		session, err := svc.SignIn(ctx, authsvc.SignInInput{Provider: authmodels.ProviderGoogle, Credential: "token", Client: clientInfo()})
		if err != nil {
			t.Fatalf("SignIn race: %v", err)
		}
		if session.SessionID == uuid.Nil {
			t.Fatal("race fallback returned empty session")
		}
	})

	t.Run("verifier failure and validation", func(t *testing.T) {
		store := newFakeStore()
		failing := newOAuth(t, store, fakeVerifier{err: errors.New("google down")})
		if _, err := failing.SignIn(ctx, authsvc.SignInInput{Provider: authmodels.ProviderGoogle, Credential: "token", Client: clientInfo()}); !errors.Is(err, services.ErrOAuthVerification) {
			t.Fatalf("verifier failure error = %v, want ErrOAuthVerification", err)
		}

		svc := newOAuth(t, store, fakeVerifier{profile: profile})
		if _, err := svc.SignIn(ctx, authsvc.SignInInput{Provider: authmodels.ProviderCredential, Credential: "token", Client: clientInfo()}); !errors.Is(err, services.ErrInvalidInput) {
			t.Fatalf("credential provider error = %v, want ErrInvalidInput", err)
		}
		if _, err := svc.SignIn(ctx, authsvc.SignInInput{Provider: authmodels.ProviderGoogle, Credential: "  ", Client: clientInfo()}); !errors.Is(err, services.ErrInvalidInput) {
			t.Fatalf("blank credential error = %v, want ErrInvalidInput", err)
		}

		unverified := profile
		unverified.EmailVerified = false
		svc = newOAuth(t, store, fakeVerifier{profile: unverified})
		if _, err := svc.SignIn(ctx, authsvc.SignInInput{Provider: authmodels.ProviderGoogle, Credential: "token", Client: clientInfo()}); !errors.Is(err, services.ErrOAuthEmailUnverified) {
			t.Fatalf("unverified error = %v, want ErrOAuthEmailUnverified", err)
		}

		blankSubject := profile
		blankSubject.ProviderAccountID = ""
		svc = newOAuth(t, store, fakeVerifier{profile: blankSubject})
		if _, err := svc.SignIn(ctx, authsvc.SignInInput{Provider: authmodels.ProviderGoogle, Credential: "token", Client: clientInfo()}); !errors.Is(err, services.ErrInvalidInput) {
			t.Fatalf("blank subject error = %v, want ErrInvalidInput", err)
		}
	})
}

func TestOAuthUsernameSanitization(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name     string
		username string
		want     string
	}{
		{"symbols and case", "GRACE.HOPPER!!", "grace_hopper"},
		{"too short gets prefix", "ab", "user_ab"},
		{"symbols only falls back", "!!!", "user"},
		{"too long is truncated", strings.Repeat("a", 35), strings.Repeat("a", 30)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := newFakeStore()
			profile := authmodels.OAuthProfile{
				Provider: authmodels.ProviderGoogle, ProviderAccountID: "google-1",
				Email: "grace@example.com", EmailVerified: true, Username: tc.username,
			}
			svc := authsvc.NewOAuthService(authsvc.OAuthDependencies{
				Users: store, Identities: store, Sessions: store, Registrations: store,
				Verifier: fakeVerifier{profile: profile}, SessionTTL: time.Hour, Locator: geo.Null{},
			})
			session, err := svc.SignIn(ctx, authsvc.SignInInput{Provider: authmodels.ProviderGoogle, Credential: "token", Client: clientInfo()})
			if err != nil {
				t.Fatalf("SignIn: %v", err)
			}
			if session.User.Username != tc.want {
				t.Fatalf("username = %q, want %q", session.User.Username, tc.want)
			}
		})
	}
}

func TestUserServiceUpdateProfile(t *testing.T) {
	ctx := context.Background()
	setup := func(t *testing.T) (*fakeStore, usersvc.UserService, uuid.UUID) {
		t.Helper()
		store := newFakeStore()
		authService, userService, _ := newServices(t, store)
		registered, err := authService.Register(ctx, authsvc.RegisterInput{Email: "ada@example.com", Password: "correct-horse-1", Username: "ada_lovelace", FirstName: "", LastName: "", Client: clientInfo()})
		if err != nil {
			t.Fatalf("Register: %v", err)
		}
		user := store.users[registered.User.ID]
		user.AvatarURL = sql.NullString{String: "https://example.com/img-url", Valid: true}
		store.users[user.ID] = user
		return store, userService, user.ID
	}

	t.Run("derives display name and preserves avatar", func(t *testing.T) {
		_, userService, userID := setup(t)
		updated, err := userService.UpdateProfile(ctx, userID, usersvc.UpdateProfileInput{FirstName: " Ada ", LastName: "Lovelace"})
		if err != nil {
			t.Fatalf("UpdateProfile: %v", err)
		}
		if updated.Name.String != "Ada Lovelace" || updated.FirstName.String != "Ada" || updated.LastName.String != "Lovelace" {
			t.Fatalf("updated user = %+v", updated)
		}
		if updated.AvatarURL.String != "https://example.com/img-url" {
			t.Fatalf("updated avatar = %q, want preserved https://example.com/img-url", updated.AvatarURL.String)
		}
		if updated.Username != "ada_lovelace" {
			t.Fatalf("updated username = %q, want preserved ada_lovelace", updated.Username)
		}
	})

	t.Run("updates username and profile fields", func(t *testing.T) {
		_, userService, userID := setup(t)
		updated, err := userService.UpdateProfile(ctx, userID, usersvc.UpdateProfileInput{
			Username: " Countess_Ada ", FirstName: "Ada", LastName: "Lovelace",
			AvatarURL: "https://example.com/a.png", Bio: "first programmer",
			BannerURL: "https://example.com/b.png",
		})
		if err != nil {
			t.Fatalf("UpdateProfile: %v", err)
		}
		if updated.Username != "countess_ada" || updated.AvatarURL.String != "https://example.com/a.png" ||
			updated.Bio.String != "first programmer" || updated.BannerURL.String != "https://example.com/b.png" {
			t.Fatalf("updated user = %+v, want new username/avatar/bio/banner", updated)
		}
	})

	t.Run("rejects invalid username and profile fields", func(t *testing.T) {
		cases := []usersvc.UpdateProfileInput{
			{FirstName: "Ada", LastName: "Lovelace", Username: "ab"},
			{FirstName: "Ada", LastName: "Lovelace", Username: "bad-name!"},
			{FirstName: "Ada", LastName: "Lovelace", Bio: strings.Repeat("a", 281)},
			{FirstName: "Ada", LastName: "Lovelace", AvatarURL: "ftp://example.com/a.png"},
			{FirstName: "Ada", LastName: "Lovelace", BannerURL: strings.Repeat("a", 2049)},
		}
		for _, tc := range cases {
			store, userService, userID := setup(t)
			if _, err := userService.UpdateProfile(ctx, userID, tc); !errors.Is(err, services.ErrInvalidInput) {
				t.Fatalf("UpdateProfile(%+v) error = %v, want ErrInvalidInput", tc, err)
			}
			if store.users[userID].Username != "ada_lovelace" {
				t.Fatalf("UpdateProfile(%+v) mutated stored user: %+v", tc, store.users[userID])
			}
		}
	})

	t.Run("rejects invalid names", func(t *testing.T) {
		cases := [][2]string{
			{"", "Lovelace"},
			{"   ", "Lovelace"},
			{"Ada", ""},
			{"Ada", "   "},
			{strings.Repeat("a", 51), "Lovelace"},
			{"Ada", strings.Repeat("a", 51)},
		}
		for _, tc := range cases {
			store, userService, userID := setup(t)
			if _, err := userService.UpdateProfile(ctx, userID, usersvc.UpdateProfileInput{FirstName: tc[0], LastName: tc[1]}); !errors.Is(err, services.ErrInvalidInput) {
				t.Fatalf("UpdateProfile(%q, %q) error = %v, want ErrInvalidInput", tc[0], tc[1], err)
			}
			if store.users[userID].FirstName.Valid {
				t.Fatalf("UpdateProfile(%q, %q) mutated stored user: %+v", tc[0], tc[1], store.users[userID])
			}
		}
	})

	t.Run("accepts fifty character names", func(t *testing.T) {
		_, userService, userID := setup(t)
		first := strings.Repeat("a", 50)
		updated, err := userService.UpdateProfile(ctx, userID, usersvc.UpdateProfileInput{FirstName: first, LastName: "Lovelace"})
		if err != nil {
			t.Fatalf("UpdateProfile: %v", err)
		}
		if updated.FirstName.String != first {
			t.Fatalf("updated first name = %q, want fifty a characters", updated.FirstName.String)
		}
	})

	t.Run("propagates repository error", func(t *testing.T) {
		store, userService, userID := setup(t)
		boom := errors.New("db down")
		store.updateProfileErr = boom
		if _, err := userService.UpdateProfile(ctx, userID, usersvc.UpdateProfileInput{FirstName: "Ada", LastName: "Lovelace"}); !errors.Is(err, boom) {
			t.Fatalf("UpdateProfile error = %v, want boom", err)
		}
	})
}

func TestOAuthLinkFlows(t *testing.T) {
	ctx := context.Background()
	profile := authmodels.OAuthProfile{
		Provider: authmodels.ProviderGoogle, ProviderAccountID: "google-1",
		Email: "Mixed@Example.com", EmailVerified: true,
		FirstName: "Mixed", LastName: "Case", Name: "Mixed Case",
	}
	newOAuth := func(t *testing.T, store *fakeStore, verifier fakeVerifier) authsvc.OAuthService {
		t.Helper()
		return authsvc.NewOAuthService(authsvc.OAuthDependencies{Users: store, Identities: store, Sessions: store, Registrations: store, Verifier: verifier, SessionTTL: time.Hour, Locator: geo.Null{}})
	}
	registerUser := func(t *testing.T, store *fakeStore, email string) uuid.UUID {
		t.Helper()
		authService, _, _ := newServices(t, store)
		registered, err := authService.Register(ctx, authsvc.RegisterInput{Email: email, Password: "correct-horse-1", Username: "mixed_case", FirstName: "", LastName: "", Client: clientInfo()})
		if err != nil {
			t.Fatalf("Register: %v", err)
		}
		return registered.User.ID
	}

	t.Run("links matching account without creating a session", func(t *testing.T) {
		store := newFakeStore()
		userID := registerUser(t, store, "mixed@example.com")
		store.identities["credential|mixed@example.com"] = authmodels.Identity{
			ID: uuid.New(), UserID: userID, Provider: authmodels.ProviderCredential,
			ProviderAccountID: "mixed@example.com",
			ProviderEmail:     sql.NullString{String: "mixed@example.com", Valid: true},
		}
		svc := newOAuth(t, store, fakeVerifier{profile: profile})

		listed, err := svc.ListLinkedAccounts(ctx, userID)
		if err != nil || len(listed) != 0 {
			t.Fatalf("ListLinkedAccounts before link = (%+v, %v), want credential filtered out", listed, err)
		}

		sessionsBefore := len(store.sessions)
		linked, err := svc.Link(ctx, authsvc.LinkInput{UserID: userID, Provider: authmodels.ProviderGoogle, Credential: "token"})
		if err != nil {
			t.Fatalf("Link: %v", err)
		}
		if len(linked) != 1 || linked[0].ProviderAccountID != "google-1" || linked[0].ProviderEmail.String != "mixed@example.com" {
			t.Fatalf("linked accounts = %+v", linked)
		}
		if len(store.sessions) != sessionsBefore {
			t.Fatalf("Link created a session: %d -> %d sessions", sessionsBefore, len(store.sessions))
		}
		if !store.users[userID].EmailVerifiedAt.Valid {
			t.Fatal("linked user email was not marked verified")
		}
	})

	t.Run("relinking same account is idempotent", func(t *testing.T) {
		store := newFakeStore()
		userID := registerUser(t, store, "mixed@example.com")
		svc := newOAuth(t, store, fakeVerifier{profile: profile})
		if _, err := svc.Link(ctx, authsvc.LinkInput{UserID: userID, Provider: authmodels.ProviderGoogle, Credential: "token"}); err != nil {
			t.Fatalf("first Link: %v", err)
		}
		linked, err := svc.Link(ctx, authsvc.LinkInput{UserID: userID, Provider: authmodels.ProviderGoogle, Credential: "token"})
		if err != nil {
			t.Fatalf("second Link: %v", err)
		}
		if len(linked) != 1 {
			t.Fatalf("linked accounts after relink = %+v, want exactly 1", linked)
		}
	})

	t.Run("rejects account linked to another user", func(t *testing.T) {
		store := newFakeStore()
		userID := registerUser(t, store, "mixed@example.com")
		store.identities["google|google-1"] = authmodels.Identity{
			ID: uuid.New(), UserID: uuid.New(), Provider: authmodels.ProviderGoogle,
			ProviderAccountID: "google-1",
			ProviderEmail:     sql.NullString{String: "mixed@example.com", Valid: true},
		}
		svc := newOAuth(t, store, fakeVerifier{profile: profile})
		if _, err := svc.Link(ctx, authsvc.LinkInput{UserID: userID, Provider: authmodels.ProviderGoogle, Credential: "token"}); !errors.Is(err, services.ErrOAuthProviderLinked) {
			t.Fatalf("Link error = %v, want ErrOAuthProviderLinked", err)
		}
		listed, err := svc.ListLinkedAccounts(ctx, userID)
		if err != nil || len(listed) != 0 {
			t.Fatalf("ListLinkedAccounts = (%+v, %v), want none linked", listed, err)
		}
	})

	t.Run("rejects second account for same provider", func(t *testing.T) {
		store := newFakeStore()
		userID := registerUser(t, store, "mixed@example.com")
		svc := newOAuth(t, store, fakeVerifier{profile: profile})
		if _, err := svc.Link(ctx, authsvc.LinkInput{UserID: userID, Provider: authmodels.ProviderGoogle, Credential: "token"}); err != nil {
			t.Fatalf("first Link: %v", err)
		}
		second := profile
		second.ProviderAccountID = "google-2"
		svc = newOAuth(t, store, fakeVerifier{profile: second})
		if _, err := svc.Link(ctx, authsvc.LinkInput{UserID: userID, Provider: authmodels.ProviderGoogle, Credential: "token"}); !errors.Is(err, services.ErrOAuthProviderLinked) {
			t.Fatalf("second Link error = %v, want ErrOAuthProviderLinked", err)
		}
		linked, err := svc.ListLinkedAccounts(ctx, userID)
		if err != nil || len(linked) != 1 || linked[0].ProviderAccountID != "google-1" {
			t.Fatalf("linked accounts = (%+v, %v), want original google-1 only", linked, err)
		}
	})

	t.Run("rejects mismatched email", func(t *testing.T) {
		store := newFakeStore()
		userID := registerUser(t, store, "mixed@example.com")
		mismatched := profile
		mismatched.ProviderAccountID = "google-9"
		mismatched.Email = "other@example.com"
		svc := newOAuth(t, store, fakeVerifier{profile: mismatched})
		if _, err := svc.Link(ctx, authsvc.LinkInput{UserID: userID, Provider: authmodels.ProviderGoogle, Credential: "token"}); !errors.Is(err, services.ErrOAuthEmailMismatch) {
			t.Fatalf("Link error = %v, want ErrOAuthEmailMismatch", err)
		}
		listed, err := svc.ListLinkedAccounts(ctx, userID)
		if err != nil || len(listed) != 0 {
			t.Fatalf("ListLinkedAccounts = (%+v, %v), want none linked", listed, err)
		}
	})

	t.Run("verifier failure and validation", func(t *testing.T) {
		store := newFakeStore()
		userID := registerUser(t, store, "mixed@example.com")

		failing := newOAuth(t, store, fakeVerifier{err: errors.New("google down")})
		if _, err := failing.Link(ctx, authsvc.LinkInput{UserID: userID, Provider: authmodels.ProviderGoogle, Credential: "token"}); !errors.Is(err, services.ErrOAuthVerification) {
			t.Fatalf("verifier failure error = %v, want ErrOAuthVerification", err)
		}

		svc := newOAuth(t, store, fakeVerifier{profile: profile})
		if _, err := svc.Link(ctx, authsvc.LinkInput{UserID: userID, Provider: authmodels.ProviderCredential, Credential: "token"}); !errors.Is(err, services.ErrInvalidInput) {
			t.Fatalf("credential provider error = %v, want ErrInvalidInput", err)
		}
		if _, err := svc.Link(ctx, authsvc.LinkInput{UserID: userID, Provider: authmodels.ProviderGoogle, Credential: "  "}); !errors.Is(err, services.ErrInvalidInput) {
			t.Fatalf("blank credential error = %v, want ErrInvalidInput", err)
		}

		unverified := profile
		unverified.EmailVerified = false
		svc = newOAuth(t, store, fakeVerifier{profile: unverified})
		if _, err := svc.Link(ctx, authsvc.LinkInput{UserID: userID, Provider: authmodels.ProviderGoogle, Credential: "token"}); !errors.Is(err, services.ErrOAuthEmailUnverified) {
			t.Fatalf("unverified error = %v, want ErrOAuthEmailUnverified", err)
		}
	})
}

type errLocator struct{}

func (errLocator) Locate(context.Context, netip.Addr) (geo.Location, error) {
	return geo.Location{}, errors.New("geo down")
}

func TestServiceErrorBranches(t *testing.T) {
	ctx := context.Background()

	t.Run("register repo error propagates", func(t *testing.T) {
		store := newFakeStore()
		boom := errors.New("insert failed")
		store.registerErr = boom
		authService, _, _ := newServices(t, store)
		_, err := authService.Register(ctx, authsvc.RegisterInput{Email: "ada@example.com", Password: "correct-horse-1", Username: "ada_lovelace", FirstName: "", LastName: "", Client: clientInfo()})
		if !errors.Is(err, boom) {
			t.Fatalf("Register error = %v, want boom", err)
		}
	})

	t.Run("login credentials generic error propagates", func(t *testing.T) {
		store := newFakeStore()
		boom := errors.New("db down")
		store.credErr = boom
		authService, _, _ := newServices(t, store)
		_, err := authService.Login(ctx, authsvc.LoginInput{Email: "ada@example.com", Password: "correct-horse-1", Client: clientInfo()})
		if !errors.Is(err, boom) {
			t.Fatalf("Login error = %v, want boom (not ErrInvalidCredentials)", err)
		}
	})

	t.Run("geo locator failure does not block register", func(t *testing.T) {
		store := newFakeStore()
		authService := authsvc.NewAuthService(authsvc.Dependencies{Users: store, Sessions: store, Registrations: store, Hasher: password.NewWithParams(password.DefaultParams), SessionTTL: time.Hour, Locator: errLocator{}})

		session, err := authService.Register(ctx, authsvc.RegisterInput{Email: "ada@example.com", Password: "correct-horse-1", Username: "ada_lovelace", FirstName: "", LastName: "", Client: clientInfo()})
		if err != nil {
			t.Fatalf("Register with failing locator: %v", err)
		}
		if session.SessionID == uuid.Nil {
			t.Fatal("empty session id")
		}
	})
}

type failingHasher struct{ err error }

func (f failingHasher) Hash(string) (string, error) { return "", f.err }

func (f failingHasher) Verify(string, string) (bool, error) { return false, f.err }

func TestAuthServiceErrorBranches(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("boom")

	t.Run("register hasher error", func(t *testing.T) {
		store := newFakeStore()
		svc := authsvc.NewAuthService(authsvc.Dependencies{Users: store, Sessions: store, Registrations: store, Hasher: failingHasher{err: boom}, SessionTTL: time.Minute, Locator: geo.Null{}})
		if _, err := svc.Register(ctx, authsvc.RegisterInput{Email: "ada@example.com", Password: "correct-horse-1", Username: "ada_lovelace", FirstName: "", LastName: "", Client: clientInfo()}); !errors.Is(err, boom) {
			t.Fatalf("Register error = %v, want boom", err)
		}
	})

	t.Run("login user fetch error", func(t *testing.T) {
		store := newFakeStore()
		authService, _, _ := newServices(t, store)
		if _, err := authService.Register(ctx, authsvc.RegisterInput{Email: "ada@example.com", Password: "correct-horse-1", Username: "ada_lovelace", FirstName: "", LastName: "", Client: clientInfo()}); err != nil {
			t.Fatalf("Register: %v", err)
		}
		store.getUserErr = boom
		if _, err := authService.Login(ctx, authsvc.LoginInput{Email: "ada@example.com", Password: "correct-horse-1", Client: clientInfo()}); !errors.Is(err, boom) {
			t.Fatalf("Login error = %v, want boom", err)
		}
	})
}

func TestAuthServiceRemainingErrorBranches(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("boom")

	t.Run("login session create failure", func(t *testing.T) {
		store := newFakeStore()
		authService, _, _ := newServices(t, store)
		if _, err := authService.Register(ctx, authsvc.RegisterInput{Email: "ada@example.com", Password: "correct-horse-1", Username: "ada_lovelace", FirstName: "", LastName: "", Client: clientInfo()}); err != nil {
			t.Fatalf("Register: %v", err)
		}
		store.createSessionErr = boom
		if _, err := authService.Login(ctx, authsvc.LoginInput{Email: "ada@example.com", Password: "correct-horse-1", Client: clientInfo()}); !errors.Is(err, boom) {
			t.Fatalf("Login error = %v, want boom", err)
		}
	})

	t.Run("oauth link verify failure", func(t *testing.T) {
		store := newFakeStore()
		authService, _, _ := newServices(t, store)
		if _, err := authService.Register(ctx, authsvc.RegisterInput{Email: "grace@example.com", Password: "correct-horse-1", Username: "grace_hopper", FirstName: "", LastName: "", Client: clientInfo()}); err != nil {
			t.Fatalf("Register: %v", err)
		}
		store.setVerifiedErr = boom
		verifier := fakeVerifier{profile: authmodels.OAuthProfile{
			Provider: authmodels.ProviderGoogle, ProviderAccountID: "g-1",
			Email: "grace@example.com", EmailVerified: true,
		}}
		svc := authsvc.NewOAuthService(authsvc.OAuthDependencies{Users: store, Identities: store, Sessions: store, Registrations: store, Verifier: verifier, SessionTTL: time.Hour, Locator: geo.Null{}})
		if _, err := svc.SignIn(ctx, authsvc.SignInInput{Provider: authmodels.ProviderGoogle, Credential: "tok", Client: clientInfo()}); !errors.Is(err, boom) {
			t.Fatalf("SignIn error = %v, want boom", err)
		}
	})

	t.Run("oauth identity user fetch failure", func(t *testing.T) {
		store := newFakeStore()
		authService, _, _ := newServices(t, store)
		if _, err := authService.Register(ctx, authsvc.RegisterInput{Email: "grace@example.com", Password: "correct-horse-1", Username: "grace_hopper", FirstName: "", LastName: "", Client: clientInfo()}); err != nil {
			t.Fatalf("Register: %v", err)
		}
		profile := authmodels.OAuthProfile{
			Provider: authmodels.ProviderGoogle, ProviderAccountID: "g-1",
			Email: "grace@example.com", EmailVerified: true,
		}
		svc := authsvc.NewOAuthService(authsvc.OAuthDependencies{Users: store, Identities: store, Sessions: store, Registrations: store, Verifier: fakeVerifier{profile: profile}, SessionTTL: time.Hour, Locator: geo.Null{}})
		if _, err := svc.SignIn(ctx, authsvc.SignInInput{Provider: authmodels.ProviderGoogle, Credential: "tok", Client: clientInfo()}); err != nil {
			t.Fatalf("link SignIn: %v", err)
		}
		store.getUserErr = boom
		if _, err := svc.SignIn(ctx, authsvc.SignInInput{Provider: authmodels.ProviderGoogle, Credential: "tok", Client: clientInfo()}); !errors.Is(err, boom) {
			t.Fatalf("returning SignIn error = %v, want boom", err)
		}
	})
}

type verifyFailHasher struct{ err error }

func (f verifyFailHasher) Hash(password string) (string, error) { return "hash", nil }

func (f verifyFailHasher) Verify(string, string) (bool, error) {
	return false, f.err
}

func TestAuthServiceMoreErrorBranches(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("boom")

	t.Run("login verify error propagates", func(t *testing.T) {
		store := newFakeStore()
		authService, _, _ := newServices(t, store)
		if _, err := authService.Register(ctx, authsvc.RegisterInput{Email: "ada@example.com", Password: "correct-horse-1", Username: "ada_lovelace", FirstName: "", LastName: "", Client: clientInfo()}); err != nil {
			t.Fatalf("Register: %v", err)
		}
		svc := authsvc.NewAuthService(authsvc.Dependencies{Users: store, Sessions: store, Registrations: store, Hasher: verifyFailHasher{err: boom}, SessionTTL: time.Minute, Locator: geo.Null{}})
		if _, err := svc.Login(ctx, authsvc.LoginInput{Email: "ada@example.com", Password: "correct-horse-1", Client: clientInfo()}); !errors.Is(err, boom) {
			t.Fatalf("Login verify error = %v, want boom", err)
		}
	})

	t.Run("oauth register generic error", func(t *testing.T) {
		store := newFakeStore()
		store.registerErr = boom
		verifier := fakeVerifier{profile: authmodels.OAuthProfile{
			Provider: authmodels.ProviderGoogle, ProviderAccountID: "g-9",
			Email: "new@example.com", EmailVerified: true,
		}}
		svc := authsvc.NewOAuthService(authsvc.OAuthDependencies{Users: store, Identities: store, Sessions: store, Registrations: store, Verifier: verifier, SessionTTL: time.Hour, Locator: nil})
		if _, err := svc.SignIn(ctx, authsvc.SignInInput{Provider: authmodels.ProviderGoogle, Credential: "tok", Client: clientInfo()}); !errors.Is(err, boom) {
			t.Fatalf("SignIn register error = %v, want boom", err)
		}
	})
}

func TestOAuthErrorBranches(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("store down")
	profile := authmodels.OAuthProfile{
		Provider: authmodels.ProviderGoogle, ProviderAccountID: "google-1",
		Email: "Grace@Example.com", EmailVerified: true, FirstName: "Grace",
	}
	newSvc := func(store *fakeStore) authsvc.OAuthService {
		return authsvc.NewOAuthService(authsvc.OAuthDependencies{Users: store, Identities: store, Sessions: store, Registrations: store, Verifier: fakeVerifier{profile: profile}, SessionTTL: time.Hour, Locator: geo.Null{}})
	}
	signIn := func(svc authsvc.OAuthService) error {
		_, err := svc.SignIn(ctx, authsvc.SignInInput{Provider: authmodels.ProviderGoogle, Credential: "token", Client: clientInfo()})
		return err
	}
	seedIdentity := func(store *fakeStore, userID uuid.UUID) {
		store.identities[identityKey(authmodels.ProviderGoogle, "google-1")] = authmodels.Identity{
			ID: uuid.New(), UserID: userID, Provider: authmodels.ProviderGoogle, ProviderAccountID: "google-1",
		}
	}
	seedUser := func(store *fakeStore, email string, verified bool) uuid.UUID {
		id := uuid.New()
		user := usersmodels.User{ID: id, Email: email}
		if verified {
			user.EmailVerifiedAt = sql.NullTime{Time: time.Now(), Valid: true}
		}
		store.users[id] = user
		store.byEmail[strings.ToLower(email)] = id
		return id
	}

	t.Run("identity found but user fetch fails", func(t *testing.T) {
		store := newFakeStore()
		seedIdentity(store, uuid.New())
		store.getUserErr = boom
		if err := signIn(newSvc(store)); !errors.Is(err, boom) {
			t.Fatalf("SignIn error = %v, want boom", err)
		}
	})

	t.Run("identity lookup generic failure", func(t *testing.T) {
		store := newFakeStore()
		store.getIdentErr = boom
		if err := signIn(newSvc(store)); !errors.Is(err, boom) {
			t.Fatalf("SignIn error = %v, want boom", err)
		}
	})

	t.Run("email lookup generic failure", func(t *testing.T) {
		store := newFakeStore()
		store.getByEmailErr = boom
		if err := signIn(newSvc(store)); !errors.Is(err, boom) {
			t.Fatalf("SignIn error = %v, want boom", err)
		}
	})

	t.Run("link-and-sign-in verified marking failures", func(t *testing.T) {
		store := newFakeStore()
		seedUser(store, "grace@example.com", false)
		store.setVerifiedErr = boom
		if err := signIn(newSvc(store)); !errors.Is(err, boom) {
			t.Fatalf("SignIn set-verified error = %v, want boom", err)
		}

		store2 := newFakeStore()
		seedUser(store2, "grace@example.com", false)
		store2.getUserErr = boom
		if err := signIn(newSvc(store2)); !errors.Is(err, boom) {
			t.Fatalf("SignIn refetch error = %v, want boom", err)
		}
	})

	t.Run("existing identity session failures", func(t *testing.T) {
		store := newFakeStore()
		store.registerErr = models.ErrConflict
		store.getIdentErr = boom
		if err := signIn(newSvc(store)); !errors.Is(err, boom) {
			t.Fatalf("SignIn existing-identity lookup error = %v, want boom", err)
		}

		store2 := newFakeStore()
		store2.registerErr = models.ErrConflict
		userID := seedUser(store2, "grace@example.com", true)
		seedIdentity(store2, userID)
		store2.getUserErr = boom
		if err := signIn(newSvc(store2)); !errors.Is(err, boom) {
			t.Fatalf("SignIn existing-identity user error = %v, want boom", err)
		}
	})

	t.Run("session creation failure", func(t *testing.T) {
		store := newFakeStore()
		userID := seedUser(store, "grace@example.com", true)
		seedIdentity(store, userID)
		store.createSessionErr = boom
		if err := signIn(newSvc(store)); !errors.Is(err, boom) {
			t.Fatalf("SignIn create-session error = %v, want boom", err)
		}
	})

	t.Run("list linked accounts store failure", func(t *testing.T) {
		store := newFakeStore()
		store.listIdentErr = boom
		if _, err := newSvc(store).ListLinkedAccounts(ctx, uuid.New()); !errors.Is(err, boom) {
			t.Fatalf("ListLinkedAccounts error = %v, want boom", err)
		}
	})

	t.Run("link branches", func(t *testing.T) {
		link := func(svc authsvc.OAuthService, userID uuid.UUID) ([]authmodels.Identity, error) {
			return svc.Link(ctx, authsvc.LinkInput{UserID: userID, Provider: authmodels.ProviderGoogle, Credential: "token"})
		}

		t.Run("user fetch failure", func(t *testing.T) {
			store := newFakeStore()
			store.getUserErr = boom
			if _, err := link(newSvc(store), uuid.New()); !errors.Is(err, boom) {
				t.Fatalf("Link error = %v, want boom", err)
			}
		})

		t.Run("already linked to same user returns list", func(t *testing.T) {
			store := newFakeStore()
			userID := seedUser(store, "grace@example.com", true)
			seedIdentity(store, userID)
			linked, err := link(newSvc(store), userID)
			if err != nil || len(linked) != 1 {
				t.Fatalf("Link = (%v, %v), want existing identity listed", linked, err)
			}
		})

		t.Run("linked to another user conflicts", func(t *testing.T) {
			store := newFakeStore()
			userID := seedUser(store, "grace@example.com", true)
			seedIdentity(store, uuid.New())
			if _, err := link(newSvc(store), userID); !errors.Is(err, services.ErrOAuthProviderLinked) {
				t.Fatalf("Link error = %v, want ErrOAuthProviderLinked", err)
			}
		})

		t.Run("identity lookup generic failure", func(t *testing.T) {
			store := newFakeStore()
			userID := seedUser(store, "grace@example.com", true)
			store.getIdentErr = boom
			if _, err := link(newSvc(store), userID); !errors.Is(err, boom) {
				t.Fatalf("Link error = %v, want boom", err)
			}
		})

		t.Run("identity list failure", func(t *testing.T) {
			store := newFakeStore()
			userID := seedUser(store, "grace@example.com", true)
			store.listIdentErr = boom
			if _, err := link(newSvc(store), userID); !errors.Is(err, boom) {
				t.Fatalf("Link error = %v, want boom", err)
			}
		})

		t.Run("same provider already linked", func(t *testing.T) {
			store := newFakeStore()
			userID := seedUser(store, "grace@example.com", true)
			store.identities[identityKey(authmodels.ProviderGoogle, "google-other")] = authmodels.Identity{
				ID: uuid.New(), UserID: userID, Provider: authmodels.ProviderGoogle, ProviderAccountID: "google-other",
			}
			if _, err := link(newSvc(store), userID); !errors.Is(err, services.ErrOAuthProviderLinked) {
				t.Fatalf("Link error = %v, want ErrOAuthProviderLinked", err)
			}
		})

		t.Run("create identity generic failure", func(t *testing.T) {
			store := newFakeStore()
			userID := seedUser(store, "grace@example.com", true)
			store.createIdentErr = boom
			if _, err := link(newSvc(store), userID); !errors.Is(err, boom) {
				t.Fatalf("Link error = %v, want boom", err)
			}
		})

		t.Run("set verified failure", func(t *testing.T) {
			store := newFakeStore()
			userID := seedUser(store, "grace@example.com", false)
			store.setVerifiedErr = boom
			if _, err := link(newSvc(store), userID); !errors.Is(err, boom) {
				t.Fatalf("Link error = %v, want boom", err)
			}
		})
	})
}
