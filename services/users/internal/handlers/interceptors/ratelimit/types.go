package ratelimit

type Limits struct {
	Read  int
	Write int
}

func (l Limits) forScope(s scope) int {
	if s == scopeRead {
		return l.Read
	}
	return l.Write
}
