package usage

import "time"

type UsageDecision struct {
	Allowed    bool
	UsageDay   time.Time
	DailyCount int
	TotalCount int64
}

type Usage struct {
	UsageDay   time.Time
	DailyCount int
	TotalCount int64
	// Remaining is -1 when the plan has no daily limit.
	Remaining int
}
