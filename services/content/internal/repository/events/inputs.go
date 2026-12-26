package events

import (
	"time"

	eventmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/events"
)

type ClaimInput struct {
	ClaimedBy string
	Lease     time.Duration
	Limit     int
}

type DeadInput struct {
	Offset int
	Limit  int
}

type DeadPage struct {
	Events []eventmodels.OutboxEvent
	Total  int64
	Offset int
	Limit  int
}

func normalizeDeadInput(in DeadInput) DeadInput {
	if in.Offset < 0 {
		in.Offset = 0
	}
	if in.Limit <= 0 {
		in.Limit = DefaultDeadLimit
	}
	if in.Limit > MaxDeadLimit {
		in.Limit = MaxDeadLimit
	}
	return in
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
