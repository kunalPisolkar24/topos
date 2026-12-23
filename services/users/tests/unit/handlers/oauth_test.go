package handlers_test

import (
	"testing"

	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
)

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
