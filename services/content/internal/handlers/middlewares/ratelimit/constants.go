package ratelimit

const (
	scopeRead   scope = "read"
	scopeCreate scope = "create"
	scopeWrite  scope = "write"
)

const refusalLogSlots = 256
