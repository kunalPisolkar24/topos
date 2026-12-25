package contracts

import "time"

type Result struct {
	Deleted int
	Claimed int
}

type Parameters struct {
	SessionCleanupBatchLimit int
	OutboxBatchLimit         int
	OutboxClaimLease         time.Duration
}
