package usersmodels_test

import (
	"strings"
	"testing"

	usersmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/users"
)

func TestNormalizeUsername(t *testing.T) {
	if got := usersmodels.NormalizeUsername("  Ada_Lovelace "); got != "ada_lovelace" {
		t.Fatalf("NormalizeUsername = %q, want ada_lovelace", got)
	}
}

func TestValidUsername(t *testing.T) {
	valid := []string{"ada", "ada_lovelace", strings.Repeat("a", usersmodels.MaxUsernameLength)}
	for _, username := range valid {
		if !usersmodels.ValidUsername(username) {
			t.Fatalf("ValidUsername(%q) = false, want true", username)
		}
	}

	invalid := []string{"", "ab", "bad-name!", "Ada", strings.Repeat("a", usersmodels.MaxUsernameLength+1)}
	for _, username := range invalid {
		if usersmodels.ValidUsername(username) {
			t.Fatalf("ValidUsername(%q) = true, want false", username)
		}
	}
}
