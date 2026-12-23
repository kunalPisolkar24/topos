package users

import (
	"regexp"
	"strings"
)

const (
	MinUsernameLength = 3
	MaxUsernameLength = 30
)

// Mirrors the users_username_format_check constraint in migration 000001.
var usernamePattern = regexp.MustCompile(`^[a-z0-9_]{3,30}$`)

func NormalizeUsername(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func ValidUsername(value string) bool {
	return usernamePattern.MatchString(value)
}
