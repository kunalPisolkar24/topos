package cache_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
	sessionsmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/sessions"
	usersmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/users"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/coalescer"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/keys"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	authrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/auth"
	sessionsrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/sessions"
	usersrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/users"
	svccache "github.com/kunalPisolkar24/detectAI/services/users/internal/services/cache"
)

type fakeStore struct {
	mu         sync.Mutex
	values     map[string][]byte
	failPrefix string
	setErr     error
	deleteErr  error
}

func newFakeStore() *fakeStore { return &fakeStore{values: map[string][]byte{}} }

func (f *fakeStore) Get(_ context.Context, key string, into any) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failPrefix != "" && strings.Contains(key, f.failPrefix) {
		return false, errors.New("store unavailable")
	}
	raw, ok := f.values[key]
	if !ok {
		return false, nil
	}
	return true, json.Unmarshal(raw, into)
}

func (f *fakeStore) Set(_ context.Context, key string, value any, _ time.Duration) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.setErr != nil {
		return f.setErr
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	f.values[key] = raw
	return nil
}

func (f *fakeStore) Delete(_ context.Context, keys ...string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.deleteErr != nil {
		return f.deleteErr
	}
	for _, key := range keys {
		delete(f.values, key)
	}
	return nil
}

func (f *fakeStore) has(key string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	_, ok := f.values[key]
	return ok
}

type fakeRepo struct {
	mu               sync.Mutex
	revokeErr        error
	revokeAllErr     error
	getByEmailErr    error
	getUserErr       error
	updateErr        error
	verifyErr        error
	registerOAuthErr error
	users            map[uuid.UUID]usersmodels.User
	byEmail          map[string]uuid.UUID
	sessions         map[uuid.UUID]sessionsmodels.Session
	identities       map[string]authmodels.Identity
	calls            map[string]int
}

func identityKey(provider authmodels.Provider, accountID string) string {
	return string(provider) + "|" + accountID
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		users:      map[uuid.UUID]usersmodels.User{},
		byEmail:    map[string]uuid.UUID{},
		sessions:   map[uuid.UUID]sessionsmodels.Session{},
		identities: map[string]authmodels.Identity{},
		calls:      map[string]int{},
	}
}

func (f *fakeRepo) inc(method string) { f.calls[method]++ }

func (f *fakeRepo) seedUser(user usersmodels.User) {
	f.users[user.ID] = user
	f.byEmail[user.Email] = user.ID
}

func (f *fakeRepo) GetUserByID(_ context.Context, id uuid.UUID) (usersmodels.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.getUserErr != nil {
		return usersmodels.User{}, f.getUserErr
	}
	f.inc("GetUserByID")
	user, ok := f.users[id]
	if !ok {
		return usersmodels.User{}, models.ErrNotFound
	}
	return user, nil
}

func (f *fakeRepo) GetUserByEmail(_ context.Context, email string) (usersmodels.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.getByEmailErr != nil {
		return usersmodels.User{}, f.getByEmailErr
	}
	f.inc("GetUserByEmail")
	id, ok := f.byEmail[email]
	if !ok {
		return usersmodels.User{}, models.ErrNotFound
	}
	return f.users[id], nil
}

func (f *fakeRepo) GetCredentialsByEmail(_ context.Context, email string) (usersmodels.Credentials, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.inc("GetCredentialsByEmail")
	id, ok := f.byEmail[email]
	if !ok {
		return usersmodels.Credentials{}, models.ErrNotFound
	}
	user := f.users[id]
	return usersmodels.Credentials{UserID: user.ID, PasswordHash: user.PasswordHash.String}, nil
}

func (f *fakeRepo) GetUserByUsername(_ context.Context, username string) (usersmodels.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.inc("GetUserByUsername")
	for _, user := range f.users {
		if user.Username == username {
			return user, nil
		}
	}
	return usersmodels.User{}, models.ErrNotFound
}

func (f *fakeRepo) UpdateUserProfile(_ context.Context, in usersrepo.UpdateUserProfileInput) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.updateErr != nil {
		return f.updateErr
	}
	f.inc("UpdateUserProfile")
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

func (f *fakeRepo) SetEmailVerified(_ context.Context, id uuid.UUID, at time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.verifyErr != nil {
		return f.verifyErr
	}
	f.inc("SetEmailVerified")
	user, ok := f.users[id]
	if !ok {
		return models.ErrNotFound
	}
	user.EmailVerifiedAt = sql.NullTime{Time: at, Valid: true}
	f.users[id] = user
	return nil
}

func (f *fakeRepo) RegisterUser(context.Context, usersmodels.User, sessionsmodels.Session, uuid.UUID) error {
	return nil
}

func (f *fakeRepo) RegisterOAuthUser(_ context.Context, in authrepo.RegisterOAuthUserInput) error {
	user, session, identityID, provider, accountID := in.User, in.Session, in.IdentityID, in.Provider, in.ProviderAccountID
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.registerOAuthErr != nil {
		return f.registerOAuthErr
	}
	f.inc("RegisterOAuthUser")
	f.seedUser(user)
	f.sessions[session.ID] = session
	f.identities[identityKey(provider, accountID)] = authmodels.Identity{
		ID: identityID, UserID: user.ID, Provider: provider, ProviderAccountID: accountID,
		ProviderEmail: sql.NullString{String: user.Email, Valid: true},
	}
	return nil
}

func (f *fakeRepo) CreateSession(_ context.Context, session sessionsmodels.Session) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.inc("CreateSession")
	f.sessions[session.ID] = session
	return nil
}

func (f *fakeRepo) GetSessionByID(_ context.Context, id uuid.UUID) (sessionsmodels.SessionLookup, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.inc("GetSessionByID")
	session, ok := f.sessions[id]
	if !ok {
		return sessionsmodels.SessionLookup{}, models.ErrNotFound
	}
	return sessionsmodels.SessionLookup{Session: session}, nil
}

func (f *fakeRepo) TouchSession(_ context.Context, in sessionsrepo.TouchSessionInput) (bool, error) {
	id, seenAt, expiresAt, maxAge := in.ID, in.SeenAt, in.ExpiresAt, in.MaxAge
	f.mu.Lock()
	defer f.mu.Unlock()
	f.inc("TouchSession")
	session, ok := f.sessions[id]
	if !ok {
		return false, nil
	}
	session.LastSeenAt = seenAt
	session.ExpiresAt = expiresAt
	if capAt := session.CreatedAt.Add(maxAge); capAt.Before(session.ExpiresAt) {
		session.ExpiresAt = capAt
	}
	f.sessions[id] = session
	return true, nil
}

func (f *fakeRepo) ListSessionsForUser(_ context.Context, userID, _ uuid.UUID) ([]sessionsmodels.SessionSummary, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.inc("ListSessionsForUser")
	var out []sessionsmodels.SessionSummary
	for _, session := range f.sessions {
		if session.UserID == userID {
			out = append(out, sessionsmodels.SessionSummary{ID: session.ID, ExpiresAt: session.ExpiresAt})
		}
	}
	return out, nil
}

func (f *fakeRepo) RevokeSession(_ context.Context, id, _ uuid.UUID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.revokeErr != nil {
		return f.revokeErr
	}
	f.inc("RevokeSession")
	session, ok := f.sessions[id]
	if !ok {
		return models.ErrNotFound
	}
	session.RevokedAt = sql.NullTime{Time: time.Now(), Valid: true}
	f.sessions[id] = session
	return nil
}

func (f *fakeRepo) RevokeAllSessionsForUser(_ context.Context, userID uuid.UUID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.revokeAllErr != nil {
		return f.revokeAllErr
	}
	f.inc("RevokeAllSessionsForUser")
	for id, session := range f.sessions {
		if session.UserID == userID {
			session.RevokedAt = sql.NullTime{Time: time.Now(), Valid: true}
			f.sessions[id] = session
		}
	}
	return nil
}

func (f *fakeRepo) CleanupExpiredSessions(_ context.Context, _ int) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.inc("CleanupExpiredSessions")
	deleted := 0
	for id, session := range f.sessions {
		if !session.ExpiresAt.After(time.Now()) {
			delete(f.sessions, id)
			deleted++
		}
	}
	return deleted, nil
}

type heldLocker struct{}

func (heldLocker) Acquire(context.Context, string, time.Duration) (string, error) {
	return "", lock.ErrLockHeld
}

func (heldLocker) Release(context.Context, string, string) error { return nil }

func testUser(email string) usersmodels.User {
	return usersmodels.User{
		ID: uuid.New(), Email: email, Username: "ada_lovelace",
		PasswordHash: sql.NullString{String: "hash", Valid: true},
		CreatedAt:    time.Now(), UpdatedAt: time.Now(),
	}
}

func testSession(userID uuid.UUID) sessionsmodels.Session {
	return sessionsmodels.Session{
		ID: uuid.New(), UserID: userID,
		ExpiresAt: time.Now().Add(time.Hour), CreatedAt: time.Now(), DeviceType: "desktop",
	}
}

func newCachedUsers(repo *fakeRepo, store *fakeStore) *svccache.CachedUsers {
	return svccache.NewCachedUsers(svccache.CachedUsersDependencies{Repo: repo, Store: store, Locker: lock.Null{}, Policy: lock.NewPolicy(time.Minute), QueryTimeout: 3 * time.Second, Flights: coalescer.NewFlightGroup(), Telemetry: observability.NullTelemetry{}})
}

func newCachedSessions(repo *fakeRepo, store *fakeStore) *svccache.CachedSessions {
	return svccache.NewCachedSessions(svccache.CachedSessionsDependencies{Repo: repo, Store: store, Locker: lock.Null{}, Policy: lock.NewPolicy(time.Minute), QueryTimeout: 3 * time.Second, Flights: coalescer.NewFlightGroup(), Telemetry: observability.NullTelemetry{}})
}

func newCachedRegistrations(repo *fakeRepo, store *fakeStore) *svccache.CachedRegistrations {
	return svccache.NewCachedRegistrations(svccache.CachedRegistrationsDependencies{Repo: repo, Store: store, QueryTimeout: 3 * time.Second})
}

func TestCachedUsersHitAndNegative(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	user := testUser("ada@example.com")
	repo.seedUser(user)
	cached := newCachedUsers(repo, newFakeStore())

	for i := 0; i < 2; i++ {
		got, err := cached.GetUserByID(ctx, user.ID)
		if err != nil || got.Email != "ada@example.com" {
			t.Fatalf("GetUserByID %d = (%+v, %v)", i, got, err)
		}
	}
	if repo.calls["GetUserByID"] != 1 {
		t.Fatalf("repo GetUserByID calls = %d, want 1 (second from cache)", repo.calls["GetUserByID"])
	}

	missingID := uuid.New()
	for i := 0; i < 2; i++ {
		if _, err := cached.GetUserByID(ctx, missingID); !errors.Is(err, models.ErrNotFound) {
			t.Fatalf("missing GetUserByID error = %v, want ErrNotFound", err)
		}
	}
	if repo.calls["GetUserByID"] != 2 {
		t.Fatalf("repo calls after negative = %d, want 2 (negative marker serves second)", repo.calls["GetUserByID"])
	}
}

func TestCachedUsersEmailPointer(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	user := testUser("ada@example.com")
	repo.seedUser(user)
	cached := newCachedUsers(repo, newFakeStore())

	for i := 0; i < 2; i++ {
		got, err := cached.GetUserByEmail(ctx, "ada@example.com")
		if err != nil || got.ID != user.ID {
			t.Fatalf("GetUserByEmail %d = (%+v, %v)", i, got, err)
		}
	}
	if repo.calls["GetUserByEmail"] != 1 {
		t.Fatalf("repo GetUserByEmail calls = %d, want 1 (pointer cached)", repo.calls["GetUserByEmail"])
	}
}

func TestCachedUsersUsernamePointerAndRename(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	user := testUser("ada@example.com")
	repo.seedUser(user)
	cached := newCachedUsers(repo, newFakeStore())

	for i := 0; i < 2; i++ {
		got, err := cached.GetUserByUsername(ctx, "ada_lovelace")
		if err != nil || got.ID != user.ID {
			t.Fatalf("GetUserByUsername %d = (%+v, %v)", i, got, err)
		}
	}
	if repo.calls["GetUserByUsername"] != 1 {
		t.Fatalf("repo GetUserByUsername calls = %d, want 1 (pointer cached)", repo.calls["GetUserByUsername"])
	}

	if err := cached.UpdateUserProfile(ctx, usersrepo.UpdateUserProfileInput{ID: user.ID, Username: "countess_ada"}); err != nil {
		t.Fatalf("UpdateUserProfile rename: %v", err)
	}
	if _, err := cached.GetUserByUsername(ctx, "ada_lovelace"); !errors.Is(err, models.ErrNotFound) {
		t.Fatalf("GetUserByUsername old handle error = %v, want ErrNotFound", err)
	}
	got, err := cached.GetUserByUsername(ctx, "countess_ada")
	if err != nil || got.Username != "countess_ada" {
		t.Fatalf("GetUserByUsername new handle = (%+v, %v), want renamed user", got, err)
	}
}

func TestCachedUsersWritesInvalidate(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	user := testUser("ada@example.com")
	repo.seedUser(user)
	cached := newCachedUsers(repo, newFakeStore())

	if _, err := cached.GetUserByEmail(ctx, "ada@example.com"); err != nil {
		t.Fatalf("seed cache: %v", err)
	}
	callsAfterSeed := repo.calls["GetUserByID"]

	if err := cached.UpdateUserProfile(ctx, usersrepo.UpdateUserProfileInput{ID: user.ID, Name: "Ada L"}); err != nil {
		t.Fatalf("UpdateUserProfile: %v", err)
	}
	got, err := cached.GetUserByID(ctx, user.ID)
	if err != nil || got.Name.String != "Ada L" {
		t.Fatalf("GetUserByID after update = (%+v, %v)", got, err)
	}
	if repo.calls["GetUserByID"] != callsAfterSeed+1 {
		t.Fatalf("repo refetch calls = %d, want %d (invalidated)", repo.calls["GetUserByID"], callsAfterSeed+1)
	}

	if err := cached.SetEmailVerified(ctx, user.ID, time.Now()); err != nil {
		t.Fatalf("SetEmailVerified: %v", err)
	}
}

func TestCachedUsersCredentialsNegative(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	cached := newCachedUsers(repo, newFakeStore())

	for i := 0; i < 2; i++ {
		if _, err := cached.GetCredentialsByEmail(ctx, "ghost@example.com"); !errors.Is(err, models.ErrNotFound) {
			t.Fatalf("GetCredentialsByEmail error = %v, want ErrNotFound", err)
		}
	}
	if repo.calls["GetCredentialsByEmail"] != 1 {
		t.Fatalf("repo credential calls = %d, want 1 (negative marker)", repo.calls["GetCredentialsByEmail"])
	}
}

func TestCachedUsersContendedLockFallsBack(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	user := testUser("ada@example.com")
	repo.seedUser(user)
	policy := lock.Policy{TTL: time.Minute, MaxAttempts: 2, BaseDelay: time.Millisecond, MaxDelay: 2 * time.Millisecond}
	cached := svccache.NewCachedUsers(svccache.CachedUsersDependencies{Repo: repo, Store: newFakeStore(), Locker: heldLocker{}, Policy: policy, QueryTimeout: 3 * time.Second, Flights: coalescer.NewFlightGroup(), Telemetry: observability.NullTelemetry{}})

	got, err := cached.GetUserByID(ctx, user.ID)
	if err != nil || got.Email != "ada@example.com" {
		t.Fatalf("GetUserByID contended = (%+v, %v), want user via unlocked fallback", got, err)
	}
}

func TestCachedSessionsHitEpochAndRevoke(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	store := newFakeStore()
	user := testUser("ada@example.com")
	repo.seedUser(user)
	session := testSession(user.ID)
	repo.sessions[session.ID] = session
	cached := newCachedSessions(repo, store)

	for i := 0; i < 2; i++ {
		lookup, err := cached.GetSessionByID(ctx, session.ID)
		if err != nil || lookup.Session.ID != session.ID {
			t.Fatalf("GetSessionByID %d = (%+v, %v)", i, lookup, err)
		}
	}
	if repo.calls["GetSessionByID"] != 1 {
		t.Fatalf("repo session calls = %d, want 1 (cache hit)", repo.calls["GetSessionByID"])
	}

	// Epoch rotation forces a refetch even with a cached entry present.
	epochKey := keys.DataKey(keys.SessionEpochResource(user.ID.String()))
	if err := store.Set(ctx, epochKey, uuid.NewString(), time.Hour); err != nil {
		t.Fatalf("seed epoch: %v", err)
	}
	if _, err := cached.GetSessionByID(ctx, session.ID); err != nil {
		t.Fatalf("GetSessionByID after epoch change: %v", err)
	}
	if repo.calls["GetSessionByID"] != 2 {
		t.Fatalf("repo session calls after epoch change = %d, want 2", repo.calls["GetSessionByID"])
	}

	if err := cached.RevokeSession(ctx, session.ID, user.ID); err != nil {
		t.Fatalf("RevokeSession: %v", err)
	}
	if _, err := cached.GetSessionByID(ctx, session.ID); !errors.Is(err, models.ErrInvalidToken) {
		t.Fatalf("GetSessionByID revoked error = %v, want ErrInvalidToken", err)
	}
}

func TestCachedSessionsLifecycle(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	store := newFakeStore()
	user := testUser("ada@example.com")
	repo.seedUser(user)
	session := testSession(user.ID)
	repo.sessions[session.ID] = session
	cached := newCachedSessions(repo, store)

	seenAt := time.Now()
	touched, err := cached.TouchSession(ctx, sessionsrepo.TouchSessionInput{ID: session.ID, SeenAt: seenAt, ExpiresAt: seenAt.Add(7 * 24 * time.Hour), MaxAge: 14 * 24 * time.Hour})
	if err != nil || !touched {
		t.Fatalf("TouchSession = (%v, %v)", touched, err)
	}

	expired := testSession(user.ID)
	expired.ExpiresAt = time.Now().Add(-time.Hour)
	repo.sessions[expired.ID] = expired
	deleted, err := cached.CleanupExpiredSessions(ctx, 10)
	if err != nil || deleted != 1 {
		t.Fatalf("CleanupExpiredSessions = (%d, %v), want 1", deleted, err)
	}

	if err := cached.RevokeAllSessionsForUser(ctx, user.ID); err != nil {
		t.Fatalf("RevokeAllSessionsForUser: %v", err)
	}
	epochKey := keys.DataKey(keys.SessionEpochResource(user.ID.String()))
	if !store.has(epochKey) {
		t.Fatal("revoke-all did not write the session epoch key")
	}
}

func TestCachedRegistrationsRegisterInvalidatesEmailKeys(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	store := newFakeStore()
	cached := newCachedRegistrations(repo, store)

	email := keys.EmailResource("ada@example.com")
	if err := store.Set(ctx, keys.DataKey(email), "stale", time.Hour); err != nil {
		t.Fatalf("seed data key: %v", err)
	}
	if err := store.Set(ctx, keys.MissKey(email), "1", time.Hour); err != nil {
		t.Fatalf("seed miss key: %v", err)
	}

	user := testUser("ada@example.com")
	if err := cached.RegisterUser(ctx, user, testSession(user.ID), uuid.New()); err != nil {
		t.Fatalf("RegisterUser: %v", err)
	}
	if store.has(keys.DataKey(email)) || store.has(keys.MissKey(email)) {
		t.Fatal("RegisterUser did not invalidate the email keys")
	}
}

func TestCachedRegistrationsRegisterOAuthUserInvalidates(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	store := newFakeStore()
	cached := newCachedRegistrations(repo, store)

	email := keys.EmailResource("grace@example.com")
	_ = store.Set(ctx, keys.DataKey(email), "stale", time.Hour)
	_ = store.Set(ctx, keys.MissKey(email), "1", time.Hour)

	user := testUser("grace@example.com")
	err := cached.RegisterOAuthUser(ctx, authrepo.RegisterOAuthUserInput{User: user, Session: testSession(user.ID), IdentityID: uuid.New(), EmailVerifiedAt: time.Now(), Provider: authmodels.ProviderGoogle, ProviderAccountID: "google-1"})
	if err != nil {
		t.Fatalf("RegisterOAuthUser: %v", err)
	}
	if repo.calls["RegisterOAuthUser"] != 1 {
		t.Fatalf("repo RegisterOAuthUser calls = %d, want 1", repo.calls["RegisterOAuthUser"])
	}
	if store.has(keys.DataKey(email)) || store.has(keys.MissKey(email)) {
		t.Fatal("RegisterOAuthUser did not invalidate email keys")
	}
}

func TestCachedUsersEmailNotFoundMarksNegative(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	cached := newCachedUsers(repo, newFakeStore())

	for i := 0; i < 2; i++ {
		if _, err := cached.GetUserByEmail(ctx, "ghost@example.com"); !errors.Is(err, models.ErrNotFound) {
			t.Fatalf("GetUserByEmail error = %v, want ErrNotFound", err)
		}
	}
	if repo.calls["GetUserByEmail"] != 1 {
		t.Fatalf("repo GetUserByEmail calls = %d, want 1 (negative marker serves second)", repo.calls["GetUserByEmail"])
	}
}

func TestCachedUsersCredentialsPositive(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	user := testUser("ada@example.com")
	repo.seedUser(user)
	cached := newCachedUsers(repo, newFakeStore())

	for i := 0; i < 2; i++ {
		creds, err := cached.GetCredentialsByEmail(ctx, "ada@example.com")
		if err != nil || creds.UserID != user.ID || creds.PasswordHash != "hash" {
			t.Fatalf("GetCredentialsByEmail = (%+v, %v)", creds, err)
		}
	}
	if repo.calls["GetCredentialsByEmail"] != 2 {
		t.Fatalf("repo credential calls = %d, want 2 (positive results are not cached)", repo.calls["GetCredentialsByEmail"])
	}
}

func TestCachedSessionsEpochErrorRefetches(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	store := newFakeStore()
	user := testUser("ada@example.com")
	repo.seedUser(user)
	session := testSession(user.ID)
	repo.sessions[session.ID] = session
	cached := newCachedSessions(repo, store)

	if _, err := cached.GetSessionByID(ctx, session.ID); err != nil {
		t.Fatalf("first GetSessionByID: %v", err)
	}
	store.failPrefix = "session_epoch"
	if _, err := cached.GetSessionByID(ctx, session.ID); err != nil {
		t.Fatalf("GetSessionByID with epoch store error: %v", err)
	}
	if repo.calls["GetSessionByID"] != 2 {
		t.Fatalf("repo session calls = %d, want 2 (epoch error forces refetch)", repo.calls["GetSessionByID"])
	}
}

type seedingLocker struct {
	onAcquire func()
}

func (l seedingLocker) Acquire(context.Context, string, time.Duration) (string, error) {
	if l.onAcquire != nil {
		l.onAcquire()
	}
	return "token", nil
}

func (l seedingLocker) Release(context.Context, string, string) error { return nil }

func TestCachedSessionsLockedDoubleCheckNegative(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	store := newFakeStore()
	user := testUser("ada@example.com")
	repo.seedUser(user)
	session := testSession(user.ID)
	repo.sessions[session.ID] = session

	missKey := keys.MissKey(keys.SessionResource(session.ID.String()))
	locker := seedingLocker{onAcquire: func() {
		_ = store.Set(context.Background(), missKey, "1", time.Minute)
	}}
	cached := svccache.NewCachedSessions(svccache.CachedSessionsDependencies{Repo: repo, Store: store, Locker: locker, Policy: lock.NewPolicy(time.Minute), QueryTimeout: 3 * time.Second, Flights: coalescer.NewFlightGroup(), Telemetry: observability.NullTelemetry{}})

	if _, err := cached.GetSessionByID(ctx, session.ID); !errors.Is(err, models.ErrInvalidToken) {
		t.Fatalf("GetSessionByID error = %v, want ErrInvalidToken from locked double-check", err)
	}
	if repo.calls["GetSessionByID"] != 0 {
		t.Fatalf("repo session calls = %d, want 0 (negative marker short-circuits)", repo.calls["GetSessionByID"])
	}
}

func TestCachedStoreErrorBranchesSwallowed(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	store := newFakeStore()
	user := testUser("ada@example.com")
	repo.seedUser(user)
	cached := newCachedUsers(repo, store)

	// put() failure is swallowed: fetch still succeeds.
	store.setErr = errors.New("redis write down")
	got, err := cached.GetUserByID(ctx, user.ID)
	if err != nil || got.ID != user.ID {
		t.Fatalf("GetUserByID with failing put = (%+v, %v), want user anyway", got, err)
	}
	store.setErr = nil

	// invalidate() failure is swallowed: update still succeeds.
	if _, err := cached.GetUserByID(ctx, user.ID); err != nil {
		t.Fatalf("seed cache: %v", err)
	}
	store.deleteErr = errors.New("redis delete down")
	if err := cached.UpdateUserProfile(ctx, usersrepo.UpdateUserProfileInput{ID: user.ID, Name: "New Name"}); err != nil {
		t.Fatalf("UpdateUserProfile with failing invalidate: %v", err)
	}
}

func TestCachedSessionsRepoErrorBranches(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	user := testUser("ada@example.com")
	repo.seedUser(user)
	session := testSession(user.ID)
	repo.sessions[session.ID] = session
	cached := newCachedSessions(repo, newFakeStore())
	boom := errors.New("db down")

	repo.revokeErr = boom
	if err := cached.RevokeSession(ctx, session.ID, user.ID); !errors.Is(err, boom) {
		t.Fatalf("RevokeSession error = %v, want boom", err)
	}
	repo.revokeAllErr = boom
	if err := cached.RevokeAllSessionsForUser(ctx, user.ID); !errors.Is(err, boom) {
		t.Fatalf("RevokeAllSessionsForUser error = %v, want boom", err)
	}
}

func TestCachedSessionsExpiredEntryRefetches(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	user := testUser("ada@example.com")
	repo.seedUser(user)
	session := testSession(user.ID)
	session.ExpiresAt = time.Now().Add(60 * time.Millisecond)
	repo.sessions[session.ID] = session
	cached := newCachedSessions(repo, newFakeStore())

	if _, err := cached.GetSessionByID(ctx, session.ID); err != nil {
		t.Fatalf("first GetSessionByID: %v", err)
	}
	time.Sleep(90 * time.Millisecond)
	lookup, err := cached.GetSessionByID(ctx, session.ID)
	if err != nil {
		t.Fatalf("second GetSessionByID: %v", err)
	}
	if lookup.Session.ID != session.ID {
		t.Fatalf("lookup = %+v", lookup)
	}
	if repo.calls["GetSessionByID"] != 2 {
		t.Fatalf("repo calls = %d, want 2 (expired entry refetched)", repo.calls["GetSessionByID"])
	}
}

func TestCachedSessionsLockedDoubleCheckHit(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	store := newFakeStore()
	user := testUser("ada@example.com")
	repo.seedUser(user)
	session := testSession(user.ID)
	repo.sessions[session.ID] = session

	resource := keys.SessionResource(session.ID.String())
	locker := seedingLocker{onAcquire: func() {
		envelope := map[string]any{
			"v": 2,
			"e": "",
			"l": sessionsmodels.SessionLookup{Session: session},
		}
		_ = store.Set(context.Background(), keys.DataKey(resource), envelope, time.Minute)
	}}
	cached := svccache.NewCachedSessions(svccache.CachedSessionsDependencies{Repo: repo, Store: store, Locker: locker, Policy: lock.NewPolicy(time.Minute), QueryTimeout: 3 * time.Second, Flights: coalescer.NewFlightGroup(), Telemetry: observability.NullTelemetry{}})

	lookup, err := cached.GetSessionByID(ctx, session.ID)
	if err != nil || lookup.Session.ID != session.ID {
		t.Fatalf("GetSessionByID = (%+v, %v), want double-checked cached hit", lookup, err)
	}
	if repo.calls["GetSessionByID"] != 0 {
		t.Fatalf("repo calls = %d, want 0 (double-check hit)", repo.calls["GetSessionByID"])
	}
}

func TestCachedUsersStoreWriteFailuresSwallowed(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	store := newFakeStore()
	user := testUser("ada@example.com")
	repo.seedUser(user)
	cached := newCachedUsers(repo, store)

	store.setErr = errors.New("redis write down")
	got, err := cached.GetUserByID(ctx, user.ID)
	if err != nil || got.ID != user.ID {
		t.Fatalf("GetUserByID with failing put = (%+v, %v), want user anyway", got, err)
	}

	store.setErr = nil
	store.deleteErr = errors.New("redis delete down")
	if err := cached.UpdateUserProfile(ctx, usersrepo.UpdateUserProfileInput{ID: user.ID, Name: "New Name"}); err != nil {
		t.Fatalf("UpdateUserProfile with failing invalidate: %v", err)
	}
}

func TestCachedSessionsStoreFailuresSwallowed(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	store := newFakeStore()
	user := testUser("ada@example.com")
	repo.seedUser(user)
	session := testSession(user.ID)
	repo.sessions[session.ID] = session
	cached := newCachedSessions(repo, store)

	store.setErr = errors.New("redis write down")
	lookup, err := cached.GetSessionByID(ctx, session.ID)
	if err != nil || lookup.Session.ID != session.ID {
		t.Fatalf("GetSessionByID with failing put = (%+v, %v), want lookup anyway", lookup, err)
	}

	store.setErr = nil
	store.deleteErr = errors.New("redis delete down")
	if err := cached.RevokeSession(ctx, session.ID, user.ID); err != nil {
		t.Fatalf("RevokeSession with failing invalidate: %v", err)
	}
}

func TestCachedSessionsVersionMismatchAndMissingMarker(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	store := newFakeStore()
	user := testUser("ada@example.com")
	repo.seedUser(user)
	session := testSession(user.ID)
	repo.sessions[session.ID] = session
	cached := newCachedSessions(repo, store)

	resource := keys.SessionResource(session.ID.String())
	stale := map[string]any{"v": 1, "e": "", "l": sessionsmodels.SessionLookup{Session: session}}
	if err := store.Set(ctx, keys.DataKey(resource), stale, time.Minute); err != nil {
		t.Fatalf("seed stale envelope: %v", err)
	}
	lookup, err := cached.GetSessionByID(ctx, session.ID)
	if err != nil || lookup.Session.ID != session.ID {
		t.Fatalf("GetSessionByID stale version = (%+v, %v)", lookup, err)
	}
	if repo.calls["GetSessionByID"] != 1 {
		t.Fatalf("repo calls = %d, want 1 (stale version treated as miss)", repo.calls["GetSessionByID"])
	}

	// Unknown session: repo ErrNotFound marks missing; second call short-circuits.
	unknownID := uuid.New()
	for i := 0; i < 2; i++ {
		if _, err := cached.GetSessionByID(ctx, unknownID); !errors.Is(err, models.ErrInvalidToken) && !errors.Is(err, models.ErrNotFound) {
			t.Fatalf("unknown session error = %v, want invalid token/not found", err)
		}
	}
	if repo.calls["GetSessionByID"] != 2 {
		t.Fatalf("repo calls = %d, want 2 (only the unknown id fetched once)", repo.calls["GetSessionByID"])
	}
}

func TestCachedUsersPointerEmptyAndEmailError(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	store := newFakeStore()
	user := testUser("ada@example.com")
	repo.seedUser(user)
	cached := newCachedUsers(repo, store)

	// Empty pointer value behaves as a miss and refetches by email.
	emailResource := keys.EmailResource("ada@example.com")
	if err := store.Set(ctx, keys.DataKey(emailResource), "", time.Hour); err != nil {
		t.Fatalf("seed empty pointer: %v", err)
	}
	got, err := cached.GetUserByEmail(ctx, "ada@example.com")
	if err != nil || got.ID != user.ID {
		t.Fatalf("GetUserByEmail empty pointer = (%+v, %v)", got, err)
	}
	if repo.calls["GetUserByEmail"] != 1 {
		t.Fatalf("repo GetUserByEmail calls = %d, want 1", repo.calls["GetUserByEmail"])
	}

	repo.getByEmailErr = errors.New("db down")
	if _, err := cached.GetUserByEmail(ctx, "other@example.com"); !errors.Is(err, repo.getByEmailErr) {
		t.Fatalf("GetUserByEmail generic error = %v, want boom propagated", err)
	}
}

func TestCachedUsersLockedDoubleCheckHit(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	store := newFakeStore()
	user := testUser("ada@example.com")
	repo.seedUser(user)

	resource := keys.UserResource(user.ID.String())
	locker := seedingLocker{onAcquire: func() {
		envelope := map[string]any{"v": 2, "user": user}
		_ = store.Set(context.Background(), keys.DataKey(resource), envelope, time.Minute)
	}}
	cached := svccache.NewCachedUsers(svccache.CachedUsersDependencies{Repo: repo, Store: store, Locker: locker, Policy: lock.NewPolicy(time.Minute), QueryTimeout: 3 * time.Second, Flights: coalescer.NewFlightGroup(), Telemetry: observability.NullTelemetry{}})

	got, err := cached.GetUserByID(ctx, user.ID)
	if err != nil || got.ID != user.ID {
		t.Fatalf("GetUserByID = (%+v, %v), want double-checked hit", got, err)
	}
	if repo.calls["GetUserByID"] != 0 {
		t.Fatalf("repo calls = %d, want 0 (double-check hit)", repo.calls["GetUserByID"])
	}
}

func TestCachedUsersVersionMismatchRefetches(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	store := newFakeStore()
	user := testUser("ada@example.com")
	repo.seedUser(user)
	cached := newCachedUsers(repo, store)

	stale := map[string]any{"v": 99, "user": user}
	if err := store.Set(ctx, keys.DataKey(keys.UserResource(user.ID.String())), stale, time.Minute); err != nil {
		t.Fatalf("seed stale envelope: %v", err)
	}
	got, err := cached.GetUserByID(ctx, user.ID)
	if err != nil || got.ID != user.ID {
		t.Fatalf("GetUserByID stale version = (%+v, %v)", got, err)
	}
	if repo.calls["GetUserByID"] != 1 {
		t.Fatalf("repo calls = %d, want 1 (stale version treated as miss)", repo.calls["GetUserByID"])
	}
}

func TestCachedUsersMissingStoreErrorProceeds(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	store := newFakeStore()
	user := testUser("ada@example.com")
	repo.seedUser(user)
	store.failPrefix = "nf:"
	cached := newCachedUsers(repo, store)

	got, err := cached.GetUserByID(ctx, user.ID)
	if err != nil || got.ID != user.ID {
		t.Fatalf("GetUserByID with failing miss-marker read = (%+v, %v), want user via fetch", got, err)
	}
}

func TestCachedSessionsMissingStoreErrorProceeds(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	store := newFakeStore()
	user := testUser("ada@example.com")
	repo.seedUser(user)
	session := testSession(user.ID)
	repo.sessions[session.ID] = session
	store.failPrefix = "nf:"
	cached := newCachedSessions(repo, store)

	lookup, err := cached.GetSessionByID(ctx, session.ID)
	if err != nil || lookup.Session.ID != session.ID {
		t.Fatalf("GetSessionByID with failing miss-marker read = (%+v, %v), want lookup via fetch", lookup, err)
	}
}

func TestCachedUsersStoreGetErrorFallsThrough(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	store := newFakeStore()
	user := testUser("ada@example.com")
	repo.seedUser(user)
	store.failPrefix = "users:user:"
	cached := newCachedUsers(repo, store)

	got, err := cached.GetUserByID(ctx, user.ID)
	if err != nil || got.ID != user.ID {
		t.Fatalf("GetUserByID with failing cache read = (%+v, %v), want repo fetch", got, err)
	}
}

func TestCachedUsersPointerStoreError(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	store := newFakeStore()
	user := testUser("ada@example.com")
	repo.seedUser(user)
	store.failPrefix = "email:"
	cached := newCachedUsers(repo, store)

	got, err := cached.GetUserByEmail(ctx, "ada@example.com")
	if err != nil || got.ID != user.ID {
		t.Fatalf("GetUserByEmail with failing pointer read = (%+v, %v), want repo fetch", got, err)
	}
}

func TestCachedUsersLockedDoubleCheckNegative(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	store := newFakeStore()
	user := testUser("ada@example.com")
	repo.seedUser(user)

	missKey := keys.MissKey(keys.UserResource(user.ID.String()))
	locker := seedingLocker{onAcquire: func() {
		_ = store.Set(context.Background(), missKey, "1", time.Minute)
	}}
	cached := svccache.NewCachedUsers(svccache.CachedUsersDependencies{Repo: repo, Store: store, Locker: locker, Policy: lock.NewPolicy(time.Minute), QueryTimeout: 3 * time.Second, Flights: coalescer.NewFlightGroup(), Telemetry: observability.NullTelemetry{}})

	if _, err := cached.GetUserByID(ctx, user.ID); !errors.Is(err, models.ErrNotFound) {
		t.Fatalf("GetUserByID double-check error = %v, want ErrNotFound", err)
	}
	if repo.calls["GetUserByID"] != 0 {
		t.Fatalf("repo calls = %d, want 0 (negative marker in double-check)", repo.calls["GetUserByID"])
	}
}

func TestCachedSessionsStoreGetErrorFallsThrough(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	store := newFakeStore()
	user := testUser("ada@example.com")
	repo.seedUser(user)
	session := testSession(user.ID)
	repo.sessions[session.ID] = session
	store.failPrefix = "users:session:"
	cached := newCachedSessions(repo, store)

	lookup, err := cached.GetSessionByID(ctx, session.ID)
	if err != nil || lookup.Session.ID != session.ID {
		t.Fatalf("GetSessionByID with failing cache read = (%+v, %v), want repo fetch", lookup, err)
	}
}

func TestCachedRegistrationsOAuthRegisterError(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	cached := newCachedRegistrations(repo, newFakeStore())
	boom := errors.New("db down")

	repo.registerOAuthErr = boom
	user := testUser("ada@example.com")
	err := cached.RegisterOAuthUser(ctx, authrepo.RegisterOAuthUserInput{User: user, Session: testSession(user.ID), IdentityID: uuid.New(), EmailVerifiedAt: time.Now(), Provider: authmodels.ProviderGoogle, ProviderAccountID: "g-1"})
	if !errors.Is(err, boom) {
		t.Fatalf("RegisterOAuthUser error = %v, want boom", err)
	}
}

func TestCachedSessionsRevokeAllError(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	cached := newCachedSessions(repo, newFakeStore())
	boom := errors.New("db down")

	repo.revokeAllErr = boom
	user := testUser("ada@example.com")
	if err := cached.RevokeAllSessionsForUser(ctx, user.ID); !errors.Is(err, boom) {
		t.Fatalf("RevokeAll error = %v, want boom", err)
	}
}

func TestCachedUsersPointerAndMissingStoreErrors(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	store := newFakeStore()
	user := testUser("ada@example.com")
	repo.seedUser(user)

	store.failPrefix = "email:"
	cached := newCachedUsers(repo, store)
	got, err := cached.GetUserByEmail(ctx, "ada@example.com")
	if err != nil || got.ID != user.ID {
		t.Fatalf("GetUserByEmail with failing pointer read = (%+v, %v), want repo fetch", got, err)
	}

	store2 := newFakeStore()
	store2.failPrefix = "nf:"
	cached2 := newCachedUsers(repo, store2)
	got, err = cached2.GetUserByID(ctx, user.ID)
	if err != nil || got.ID != user.ID {
		t.Fatalf("GetUserByID with failing miss read = (%+v, %v), want repo fetch", got, err)
	}
}

func TestCachedUsersRepoWriteErrorsPropagate(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	user := testUser("ada@example.com")
	repo.seedUser(user)
	cached := newCachedUsers(repo, newFakeStore())
	boom := errors.New("db down")

	repo.updateErr = boom
	if err := cached.UpdateUserProfile(ctx, usersrepo.UpdateUserProfileInput{ID: user.ID, Name: "X"}); !errors.Is(err, boom) {
		t.Fatalf("UpdateUserProfile error = %v, want boom", err)
	}
	repo.verifyErr = boom
	if err := cached.SetEmailVerified(ctx, user.ID, time.Now()); !errors.Is(err, boom) {
		t.Fatalf("SetEmailVerified error = %v, want boom", err)
	}
}
