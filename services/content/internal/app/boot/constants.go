package boot

import "time"

const (
	bootBudget           = 10 * time.Second
	connectRetryInterval = 500 * time.Millisecond
	disconnectBudget     = 5 * time.Second
	redisBootBudget      = 5 * time.Second
)

// The RPC budget sits above the driver's five-second server-selection timeout
// so an unreachable source answers UNAVAILABLE before the deadline fires.
const rpcTimeout = 8 * time.Second
