package authmodels_test

import (
	"strings"
	"testing"

	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
)

func TestNormalizeUsername(t *testing.T) {
	if got := authmodels.NormalizeUsername("  Ada_Lovelace "); got != "ada_lovelace" {
		t.Fatalf("NormalizeUsername = %q, want ada_lovelace", got)
	}
}

func TestValidUsername(t *testing.T) {
	valid := []string{"ada", "ada_lovelace", strings.Repeat("a", authmodels.MaxUsernameLength)}
	for _, username := range valid {
		if !authmodels.ValidUsername(username) {
			t.Fatalf("ValidUsername(%q) = false, want true", username)
		}
	}

	invalid := []string{"", "ab", "bad-name!", "Ada", strings.Repeat("a", authmodels.MaxUsernameLength+1)}
	for _, username := range invalid {
		if authmodels.ValidUsername(username) {
			t.Fatalf("ValidUsername(%q) = true, want false", username)
		}
	}
}
