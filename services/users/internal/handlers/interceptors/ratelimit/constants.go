package ratelimit

type scope string

const (
	scopeRead  scope = "read"
	scopeWrite scope = "write"
)

const refusalLogSlots = 256
