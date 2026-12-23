package inference

import (
	"context"

	"github.com/google/uuid"
)

// UsageGate is the daily allowance check and accounting the facade runs
// around inference work. A nil gate disables both.
type UsageGate interface {
	Check(ctx context.Context, userID uuid.UUID) error
	Charge(ctx context.Context, userID uuid.UUID)
}
