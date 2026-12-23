package auth

import "regexp"

const (
	maxCleanupBatch = 10000
	maxNameLength   = 50
	maxBioLength    = 280
	maxURLLength    = 2048
	minUsernameLen  = 3
	maxUsernameLen  = 30
	// usernameAttempts bounds suffix retries when deriving an OAuth username.
	usernameAttempts = 100
)

// Mirrors the users_username_format_check constraint in migration 000001.
var usernamePattern = regexp.MustCompile(`^[a-z0-9_]{3,30}$`)
