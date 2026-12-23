package oauth_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"go.uber.org/zap"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/auth/oauth"
)

const testClientID = "test-google-client-id"

type googleFixture struct {
	key    *rsa.PrivateKey
	server *httptest.Server
}

func newGoogleFixture(t *testing.T) *googleFixture {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	fixture := &googleFixture{key: key}
	fixture.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n := base64.RawURLEncoding.EncodeToString(key.PublicKey.N.Bytes())
		e := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.PublicKey.E)).Bytes())
		body, _ := json.Marshal(map[string]any{
			"keys": []map[string]any{{
				"kty": "RSA", "kid": "test-key", "use": "sig", "alg": "RS256", "n": n, "e": e,
			}},
		})
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	t.Cleanup(fixture.server.Close)
	return fixture
}

func (f *googleFixture) Verifier(t *testing.T) *oauth.Verifier {
	t.Helper()
	verifier, err := oauth.NewWithEndpoints(testClientID, f.server.URL, "http://127.0.0.1/user", "http://127.0.0.1/emails", zap.NewNop())
	if err != nil {
		t.Fatalf("NewWithEndpoints: %v", err)
	}
	return verifier
}

func (f *googleFixture) token(t *testing.T, claims jwt.MapClaims) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = "test-key"
	raw, err := token.SignedString(f.key)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	return raw
}

func validGoogleClaims() jwt.MapClaims {
	now := time.Now()
	return jwt.MapClaims{
		"iss": "https://accounts.google.com", "aud": testClientID,
		"sub": "google-subject-1", "email": "ada@example.com", "email_verified": true,
		"given_name": "Ada", "family_name": "Lovelace", "name": "Ada Lovelace",
		"picture": "https://example.com/ada.png", "iat": now.Unix(), "exp": now.Add(time.Hour).Unix(),
	}
}

func TestNewRequiresClientID(t *testing.T) {
	if _, err := oauth.New("", zap.NewNop()); err == nil {
		t.Fatal("New with empty client id succeeded, want error")
	}
	if _, err := oauth.NewWithEndpoints(" ", "http://127.0.0.1/certs", "http://127.0.0.1/user", "http://127.0.0.1/emails", zap.NewNop()); err == nil {
		t.Fatal("NewWithEndpoints with blank client id succeeded, want error")
	}
}

func TestVerifyGoogleHappyPath(t *testing.T) {
	fixture := newGoogleFixture(t)
	verifier := fixture.Verifier(t)

	profile, err := verifier.Verify(context.Background(), authmodels.ProviderGoogle, fixture.token(t, validGoogleClaims()))
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if profile.ProviderAccountID != "google-subject-1" || profile.Email != "ada@example.com" || !profile.EmailVerified ||
		profile.FirstName != "Ada" || profile.LastName != "Lovelace" || profile.AvatarURL == "" {
		t.Fatalf("profile = %+v", profile)
	}
}

func TestVerifyGoogleRejects(t *testing.T) {
	fixture := newGoogleFixture(t)
	verifier := fixture.Verifier(t)
	ctx := context.Background()

	mutate := func(mutate func(jwt.MapClaims)) string {
		claims := validGoogleClaims()
		mutate(claims)
		return fixture.token(t, claims)
	}
	cases := []struct {
		name  string
		token string
	}{
		{"wrong issuer", mutate(func(c jwt.MapClaims) { c["iss"] = "https://evil.example" })},
		{"wrong audience", mutate(func(c jwt.MapClaims) { c["aud"] = "someone-else" })},
		{"missing email", mutate(func(c jwt.MapClaims) { delete(c, "email") })},
		{"missing subject", mutate(func(c jwt.MapClaims) { delete(c, "sub") })},
		{"expired", mutate(func(c jwt.MapClaims) { c["exp"] = time.Now().Add(-time.Hour).Unix() })},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := verifier.Verify(ctx, authmodels.ProviderGoogle, tc.token); err == nil {
				t.Fatalf("Verify(%s) succeeded, want error", tc.name)
			}
		})
	}

	if _, err := verifier.Verify(ctx, authmodels.ProviderGoogle, "garbage"); err == nil {
		t.Fatal("Verify(garbage) succeeded, want error")
	}
	if _, err := verifier.Verify(ctx, authmodels.Provider("gitlab"), "x"); err == nil {
		t.Fatal("Verify(unsupported provider) succeeded, want error")
	}
}

func TestVerifyGitHubHappyPath(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/user", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer token-123" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"id":42,"login":"ada","name":"Ada Lovelace","avatar_url":"https://example.com/a.png"}`))
	})
	mux.HandleFunc("/emails", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[
			{"email":"other@example.com","primary":false,"verified":true},
			{"email":"unverified@example.com","primary":true,"verified":false},
			{"email":"ada@example.com","primary":true,"verified":true}
		]`))
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	verifier, err := oauth.NewWithEndpoints(testClientID, "http://127.0.0.1/certs", server.URL+"/user", server.URL+"/emails", zap.NewNop())
	if err != nil {
		t.Fatalf("NewWithEndpoints: %v", err)
	}

	profile, err := verifier.Verify(context.Background(), authmodels.ProviderGitHub, "token-123")
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if profile.ProviderAccountID != "42" || profile.Email != "ada@example.com" || profile.FirstName != "Ada" || profile.LastName != "Lovelace" || profile.Username != "ada" || profile.AvatarURL != "https://example.com/a.png" {
		t.Fatalf("profile = %+v", profile)
	}
}

func TestVerifyGitHubRejects(t *testing.T) {
	cases := []struct {
		name    string
		user    string
		emails  string
		statusU int
	}{
		{"user unauthorized", `{"id":42}`, `[]`, http.StatusUnauthorized},
		{"user without id", `{"login":"ada"}`, `[{"email":"a@x","primary":true,"verified":true}]`, http.StatusOK},
		{"no primary verified email", `{"id":42,"login":"ada"}`, `[{"email":"a@x","primary":true,"verified":false}]`, http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc("/user", func(w http.ResponseWriter, _ *http.Request) {
				if tc.statusU != http.StatusOK {
					w.WriteHeader(tc.statusU)
					return
				}
				_, _ = w.Write([]byte(tc.user))
			})
			mux.HandleFunc("/emails", func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(tc.emails))
			})
			server := httptest.NewServer(mux)
			defer server.Close()

			verifier, err := oauth.NewWithEndpoints(testClientID, "http://127.0.0.1/certs", server.URL+"/user", server.URL+"/emails", zap.NewNop())
			if err != nil {
				t.Fatalf("NewWithEndpoints: %v", err)
			}
			if _, err := verifier.Verify(context.Background(), authmodels.ProviderGitHub, "tok"); err == nil {
				t.Fatalf("Verify(%s) succeeded, want error", tc.name)
			}
		})
	}
}

func TestNewWithEndpointsBadCertsURL(t *testing.T) {
	if _, err := oauth.NewWithEndpoints(testClientID, "://bad-url", "http://127.0.0.1/user", "http://127.0.0.1/emails", zap.NewNop()); err == nil {
		t.Fatal("NewWithEndpoints with bad certs URL succeeded, want error")
	}
}

func TestVerifyGitHubMalformedJSON(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/user", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"id":42,"login":"ada"}`))
	})
	mux.HandleFunc("/emails", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`not-json`))
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	verifier, err := oauth.NewWithEndpoints(testClientID, "http://127.0.0.1/certs", server.URL+"/user", server.URL+"/emails", zap.NewNop())
	if err != nil {
		t.Fatalf("NewWithEndpoints: %v", err)
	}
	if _, err := verifier.Verify(context.Background(), authmodels.ProviderGitHub, "tok"); err == nil {
		t.Fatal("Verify with malformed emails JSON succeeded, want error")
	}
}
