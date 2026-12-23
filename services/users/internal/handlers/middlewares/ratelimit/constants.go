package ratelimit

// Scope is the rate-limit bucket a route or GraphQL field draws from.
type Scope string

const (
	ScopeRead  Scope = "read"
	ScopeWrite Scope = "write"
)

const refusalLogSlots = 256
