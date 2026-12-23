package handlers_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	usershandler "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/users"
	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
)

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

func TestMeWithoutServiceIsUnimplemented(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)

	usershandler.NewREST(nil).Me(c)

	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("GET /me without service status = %d, want %d", rec.Code, http.StatusNotImplemented)
	}
}
