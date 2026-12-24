package boot

import "time"

const (
	bootBudget           = 10 * time.Second
	connectRetryInterval = 500 * time.Millisecond
	disconnectBudget     = 5 * time.Second
	redisBootBudget      = 5 * time.Second
	telemetryBudget      = 15 * time.Second
)
