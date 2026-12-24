package router

import "time"

const (
	healthPath = "/api/v1/health"
	readyPath  = "/api/v1/ready"
)

// The RPC budget sits above the driver's five-second server-selection timeout
// so an unreachable source answers UNAVAILABLE before the deadline fires.
const rpcTimeout = 8 * time.Second
