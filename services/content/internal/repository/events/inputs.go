package events

import "time"

type ClaimInput struct {
	ClaimedBy string
	Lease     time.Duration
	Limit     int
}

func normalizeClaimLimit(limit int) int {
	if limit <= 0 {
		return DefaultClaimLimit
	}
	if limit > MaxClaimLimit {
		return MaxClaimLimit
	}
	return limit
}
