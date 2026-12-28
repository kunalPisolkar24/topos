package boot

import "time"

const (
	bootBudget      = 10 * time.Second
	telemetryBudget = 15 * time.Second
	kafkaBudget     = 10 * time.Second
)
