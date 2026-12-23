package authmodels_test

import (
	"testing"

	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
)

func TestProviderValid(t *testing.T) {
	for _, p := range []authmodels.Provider{authmodels.ProviderCredential, authmodels.ProviderGoogle, authmodels.ProviderGitHub} {
		if !p.Valid() {
			t.Errorf("Provider(%q).Valid() = false, want true", p)
		}
	}
	for _, p := range []authmodels.Provider{"", "password", "gitlab"} {
		if p.Valid() {
			t.Errorf("Provider(%q).Valid() = true, want false", p)
		}
	}
}

func TestProviderIsOAuth(t *testing.T) {
	if !authmodels.ProviderGoogle.IsOAuth() || !authmodels.ProviderGitHub.IsOAuth() {
		t.Fatal("google/github should be OAuth providers")
	}
	if authmodels.ProviderCredential.IsOAuth() || authmodels.Provider("").IsOAuth() {
		t.Fatal("credential/empty must not be OAuth providers")
	}
}
