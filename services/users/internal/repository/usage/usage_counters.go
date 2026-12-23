package usage

import (
	"context"
	"time"

	"github.com/google/uuid"

	usagemodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/usage"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/db/sqlc"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/repository/pgutil"
)

func (r *UsageStore) ConsumeUsage(ctx context.Context, userID uuid.UUID, day time.Time, limit int) (usagemodels.UsageDecision, error) {
	row, err := r.queries.ConsumeUsage(ctx, sqlc.ConsumeUsageParams{
		UserID:     userID,
		Day:        pgutil.Date(day),
		DailyLimit: int32(limit),
	})
	if err != nil {
		return usagemodels.UsageDecision{}, pgutil.Wrap("consume usage", err, nil, nil)
	}
	return usagemodels.UsageDecision{
		Allowed:    row.Allowed,
		UsageDay:   row.UsageDay.Time,
		DailyCount: int(row.DailyCount),
		TotalCount: row.TotalCount,
	}, nil
}

func (r *UsageStore) GetUsage(ctx context.Context, userID uuid.UUID, day time.Time, limit int) (usagemodels.Usage, error) {
	row, err := r.queries.GetUsage(ctx, sqlc.GetUsageParams{
		UserID:     userID,
		Day:        pgutil.Date(day),
		DailyLimit: int32(limit),
	})
	if err != nil {
		return usagemodels.Usage{}, pgutil.Wrap("get usage", err, nil, nil)
	}
	return usagemodels.Usage{
		UsageDay:   row.UsageDay.Time,
		DailyCount: int(row.DailyCount),
		TotalCount: row.TotalCount,
		Remaining:  int(row.Remaining),
	}, nil
}
