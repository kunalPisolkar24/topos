package ratelimit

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
