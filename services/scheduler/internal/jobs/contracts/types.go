package contracts

import "time"

// Result carries the counters returned by the users service; each job fills
// only the fields its endpoint reports.
type Result struct {
	Deleted  int
	Canceled int
	Applied  int
	Stale    int
	Ignored  int
	Retried  int
	Orphaned int
}

// Parameters are the resolved request values shared by the jobs.
type Parameters struct {
	SweepEnvironment          string
	SessionCleanupBatchLimit  int
	PaymentSweepBatchLimit    int
	PaymentEventsCleanupLimit int
	PaymentEventsOlderThan    time.Duration
	PaymentBatchLimit         int
	PaymentBatchLease         time.Duration
}
