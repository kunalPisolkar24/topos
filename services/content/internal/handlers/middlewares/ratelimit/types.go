package ratelimit

// Scope is the rate-limit bucket a route or GraphQL field draws from.
type Scope string

const (
	ScopeRead   Scope = "read"
	ScopeCreate Scope = "create"
	ScopeWrite  Scope = "write"
)

type Limits struct {
	Read   int
	Create int
	Write  int
}

func (l Limits) forScope(s Scope) int {
	switch s {
	case ScopeRead:
		return l.Read
	case ScopeCreate:
		return l.Create
	default:
		return l.Write
	}
}
