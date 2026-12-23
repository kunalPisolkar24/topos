// Package usage resolves daily analysis limits. Failures fail open:
// only a definitive exhausted allowance refuses work.
package usage

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
)

type Service struct {
	counter    Counter
	dailyLimit int
	logger     *zap.Logger
	telemetry  observability.Telemetry
}

func NewService(deps Dependencies) *Service {
	logger := deps.Logger
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{
		counter:    deps.Counter,
		dailyLimit: deps.DailyLimit,
		logger:     logger,
		telemetry:  deps.Telemetry,
	}
}

var _ services.UsageService = (*Service)(nil)

// Check refuses only when the caller's daily allowance is definitively
// exhausted. Store failures fail open.
func (s *Service) Check(ctx context.Context, userID uuid.UUID) error {
	limit, premium, err := s.effectiveLimit(ctx, userID)
	if err != nil {
		observability.FromContext(ctx, s.logger).Warn("usage: limit resolution failed open", zap.String("user_id", userID.String()), zap.Error(err))
		return nil
	}
	if premium || limit <= 0 {
		return nil
	}
	usage, err := s.counter.GetUsage(ctx, userID, today(), limit)
	if err != nil {
		observability.FromContext(ctx, s.logger).Warn("usage: gate check failed open", zap.String("user_id", userID.String()), zap.Error(err))
		return nil
	}
	if usage.Remaining == 0 {
		if s.telemetry != nil {
			s.telemetry.RecordUsageRefusal()
		}
		return services.ErrLimitExceeded
	}
	return nil
}

// Charge records one successful analysis. Failures are logged and dropped;
// they never fail the completed work.
func (s *Service) Charge(ctx context.Context, userID uuid.UUID) {
	limit, premium, err := s.effectiveLimit(ctx, userID)
	if err != nil {
		observability.FromContext(ctx, s.logger).Warn("usage: limit resolution failed, charging at configured limit", zap.String("user_id", userID.String()), zap.Error(err))
		limit, premium = s.dailyLimit, false
	}
	if _, err := s.counter.ConsumeUsage(ctx, userID, today(), limit); err != nil {
		observability.FromContext(ctx, s.logger).Warn("usage: charge failed", zap.String("user_id", userID.String()), zap.Error(err))
		return
	}
	if s.telemetry != nil {
		s.telemetry.RecordUsageCharge(premium)
	}
}

// Usage returns the caller's allowance snapshot for display.
func (s *Service) Usage(ctx context.Context, userID uuid.UUID) (services.UsageView, error) {
	limit, premium, err := s.effectiveLimit(ctx, userID)
	if err != nil {
		observability.FromContext(ctx, s.logger).Warn("usage: limit resolution failed, reporting configured limit", zap.String("user_id", userID.String()), zap.Error(err))
		limit, premium = s.dailyLimit, false
	}
	usage, err := s.counter.GetUsage(ctx, userID, today(), limit)
	if err != nil {
		return services.UsageView{}, err
	}
	effectiveLimit := limit
	if premium {
		effectiveLimit = 0
	}
	return services.UsageView{
		DailyCount: usage.DailyCount,
		TotalCount: usage.TotalCount,
		Remaining:  usage.Remaining,
		DailyLimit: effectiveLimit,
		Premium:    premium,
	}, nil
}

// effectiveLimit resolves the caller's daily limit: the configured limit.
func (s *Service) effectiveLimit(ctx context.Context, userID uuid.UUID) (limit int, premium bool, err error) {
	return s.dailyLimit, false, nil
}

func today() time.Time {
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}
