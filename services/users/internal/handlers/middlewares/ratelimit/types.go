package ratelimit

// Scope is the rate-limit bucket a route or GraphQL field draws from.
type Scope string

const (
	ScopeRead  Scope = "read"
	ScopeWrite Scope = "write"
)

type Limits struct {
	Read  int
	Write int
}

func (l Limits) forScope(s Scope) int {
	if s == ScopeRead {
		return l.Read
	}
	return l.Write
}
