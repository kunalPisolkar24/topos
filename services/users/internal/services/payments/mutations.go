package payments

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	paymentmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/payments"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/paddle"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
)

func (s *PaymentService) CancelSubscription(ctx context.Context, userID uuid.UUID, effectiveFrom services.EffectiveFrom) (services.SubscriptionView, error) {
	const op = "cancel subscription"
	if !validEffectiveFrom(effectiveFrom) {
		return services.SubscriptionView{}, invalidErr(op)
	}
	sub, err := s.loadCurrentForMutation(ctx, userID, op)
	if err != nil {
		return services.SubscriptionView{}, err
	}
	if sub.Status == paymentmodels.SubscriptionStatusCanceled {
		return s.subscriptionView(ctx, sub), nil
	}
	if scheduledAction(sub) != "" {
		return services.SubscriptionView{}, lockedErr(op)
	}
	switch sub.Status {
	case paymentmodels.SubscriptionStatusActive, paymentmodels.SubscriptionStatusTrialing, paymentmodels.SubscriptionStatusPastDue:
	case paymentmodels.SubscriptionStatusPaused:
		if effectiveFrom != services.EffectiveFromImmediately {
			return services.SubscriptionView{}, invalidErr(op)
		}
	default:
		return services.SubscriptionView{}, lockedErr(op)
	}
	if s.paddle == nil {
		return services.SubscriptionView{}, paddleUnavailableErr(op)
	}
	result, err := s.paddle.CancelSubscription(ctx, sub.Environment, sub.SubscriptionID, effectiveString(effectiveFrom))
	if err != nil {
		return services.SubscriptionView{}, mapPaddleMutationError(op, err, s.logger)
	}
	merged := mergePaddleSubscription(*sub, result)
	s.persistSubscription(ctx, &merged, userID)
	return s.subscriptionView(ctx, &merged), nil
}

func (s *PaymentService) PauseSubscription(ctx context.Context, userID uuid.UUID, opts services.PauseOptions) (services.SubscriptionView, error) {
	const op = "pause subscription"
	if !validEffectiveFrom(opts.EffectiveFrom) || !validOnResume(opts.OnResume) {
		return services.SubscriptionView{}, invalidErr(op)
	}
	sub, err := s.loadCurrentForMutation(ctx, userID, op)
	if err != nil {
		return services.SubscriptionView{}, err
	}
	now := time.Now().UTC()
	if !opts.ResumeAt.IsZero() && !opts.ResumeAt.After(now) {
		return services.SubscriptionView{}, invalidErr(op)
	}
	if opts.OnResume == services.OnResumeContinueExistingBillingPeriod && sub.Status == paymentmodels.SubscriptionStatusPastDue {
		return services.SubscriptionView{}, invalidErr(op)
	}
	if sub.Status == paymentmodels.SubscriptionStatusCanceled {
		return services.SubscriptionView{}, lockedErr(op)
	}
	if sub.Status == paymentmodels.SubscriptionStatusPaused {
		if opts.ResumeAt.IsZero() {
			return s.subscriptionView(ctx, sub), nil
		}
		if sub.ScheduledResumeAt.Valid && sub.ScheduledResumeAt.Time.Equal(opts.ResumeAt) {
			return s.subscriptionView(ctx, sub), nil
		}
		return services.SubscriptionView{}, lockedErr(op)
	}
	switch scheduledAction(sub) {
	case paymentmodels.ScheduledActionPause:
		scheduledResume := time.Time{}
		if sub.ScheduledResumeAt.Valid {
			scheduledResume = sub.ScheduledResumeAt.Time
		}
		if opts.ResumeAt.Equal(scheduledResume) {
			return s.subscriptionView(ctx, sub), nil
		}
		return services.SubscriptionView{}, lockedErr(op)
	case "":
	default:
		return services.SubscriptionView{}, lockedErr(op)
	}
	switch sub.Status {
	case paymentmodels.SubscriptionStatusActive, paymentmodels.SubscriptionStatusTrialing, paymentmodels.SubscriptionStatusPastDue:
	default:
		return services.SubscriptionView{}, lockedErr(op)
	}
	if opts.EffectiveFrom == services.EffectiveFromNextBillingPeriod && !opts.ResumeAt.IsZero() &&
		sub.CurrentPeriodEnd.Valid && !opts.ResumeAt.After(sub.CurrentPeriodEnd.Time) {
		return services.SubscriptionView{}, invalidErr(op)
	}
	if s.paddle == nil {
		return services.SubscriptionView{}, paddleUnavailableErr(op)
	}
	result, err := s.paddle.PauseSubscription(ctx, sub.Environment, sub.SubscriptionID,
		effectiveString(opts.EffectiveFrom), opts.ResumeAt, onResumeString(opts.OnResume))
	if err != nil {
		return services.SubscriptionView{}, mapPaddleMutationError(op, err, s.logger)
	}
	merged := mergePaddleSubscription(*sub, result)
	s.persistSubscription(ctx, &merged, userID)
	return s.subscriptionView(ctx, &merged), nil
}

func (s *PaymentService) ResumeSubscription(ctx context.Context, userID uuid.UUID, opts services.ResumeOptions) (services.SubscriptionView, error) {
	const op = "resume subscription"
	if !validOnResume(opts.OnResume) {
		return services.SubscriptionView{}, invalidErr(op)
	}
	if opts.Immediate && !opts.At.IsZero() {
		return services.SubscriptionView{}, invalidErr(op)
	}
	if !opts.Immediate && opts.At.IsZero() {
		return services.SubscriptionView{}, invalidErr(op)
	}
	now := time.Now().UTC()
	resumePoint := now
	effectiveFrom := paddle.EffectiveImmediately
	if !opts.Immediate {
		if !opts.At.After(now) {
			return services.SubscriptionView{}, invalidErr(op)
		}
		resumePoint = opts.At
		effectiveFrom = opts.At.UTC().Format(time.RFC3339)
	}
	sub, err := s.loadCurrentForMutation(ctx, userID, op)
	if err != nil {
		return services.SubscriptionView{}, err
	}
	if opts.OnResume == services.OnResumeContinueExistingBillingPeriod && sub.CurrentPeriodEnd.Valid &&
		resumePoint.After(sub.CurrentPeriodEnd.Time) {
		return services.SubscriptionView{}, invalidErr(op)
	}
	switch {
	case sub.Status == paymentmodels.SubscriptionStatusPaused:
	case scheduledAction(sub) == paymentmodels.ScheduledActionPause && (sub.Status == paymentmodels.SubscriptionStatusActive || sub.Status == paymentmodels.SubscriptionStatusTrialing || sub.Status == paymentmodels.SubscriptionStatusPastDue):
		if opts.Immediate {
			return services.SubscriptionView{}, invalidErr(op)
		}
	default:
		return services.SubscriptionView{}, lockedErr(op)
	}
	if s.paddle == nil {
		return services.SubscriptionView{}, paddleUnavailableErr(op)
	}
	result, err := s.paddle.ResumeSubscription(ctx, sub.Environment, sub.SubscriptionID,
		effectiveFrom, onResumeString(opts.OnResume))
	if err != nil {
		return services.SubscriptionView{}, mapPaddleMutationError(op, err, s.logger)
	}
	merged := mergePaddleSubscription(*sub, result)
	s.persistSubscription(ctx, &merged, userID)
	return s.subscriptionView(ctx, &merged), nil
}

func (s *PaymentService) RemoveScheduledChange(ctx context.Context, userID uuid.UUID) (services.SubscriptionView, error) {
	const op = "remove scheduled change"
	sub, err := s.loadCurrentForMutation(ctx, userID, op)
	if err != nil {
		return services.SubscriptionView{}, err
	}
	if scheduledAction(sub) == "" {
		return s.subscriptionView(ctx, sub), nil
	}
	if s.paddle == nil {
		return services.SubscriptionView{}, paddleUnavailableErr(op)
	}
	result, err := s.paddle.RemoveScheduledChange(ctx, sub.Environment, sub.SubscriptionID)
	if err != nil {
		return services.SubscriptionView{}, mapPaddleMutationError(op, err, s.logger)
	}
	merged := mergePaddleSubscription(*sub, result)
	s.persistSubscription(ctx, &merged, userID)
	return s.subscriptionView(ctx, &merged), nil
}

func (s *PaymentService) GetUpdatePaymentMethodTransaction(ctx context.Context, userID uuid.UUID) (string, error) {
	const op = "get update payment method transaction"
	sub, err := s.loadCurrentForMutation(ctx, userID, op)
	if err != nil {
		return "", err
	}
	switch sub.Status {
	case paymentmodels.SubscriptionStatusActive, paymentmodels.SubscriptionStatusPastDue:
	default:
		return "", lockedErr(op)
	}
	if s.paddle == nil {
		return "", paddleUnavailableErr(op)
	}
	transactionID, err := s.paddle.GetUpdatePaymentMethodTransaction(ctx, sub.Environment, sub.SubscriptionID)
	if err != nil {
		s.logger.Warn("services: get update payment method transaction failed", zap.String("environment", sub.Environment), zap.Error(err))
		return "", mapPaddleMutationError(op, err, s.logger)
	}
	return transactionID, nil
}

func (s *PaymentService) UpdatePaymentAddress(ctx context.Context, userID uuid.UUID, in services.UpdatePaymentAddressInput) (services.SubscriptionView, error) {
	const op = "update payment address"
	update, valid := normalizeAddressUpdate(in)
	if !valid {
		return services.SubscriptionView{}, invalidErr(op)
	}
	sub, err := s.loadCurrentForMutation(ctx, userID, op)
	if err != nil {
		return services.SubscriptionView{}, err
	}
	switch sub.Status {
	case paymentmodels.SubscriptionStatusActive, paymentmodels.SubscriptionStatusPastDue:
	default:
		return services.SubscriptionView{}, lockedErr(op)
	}
	if !sub.AddressID.Valid || sub.AddressID.String == "" {
		return services.SubscriptionView{}, fmt.Errorf("services: %s: %w", op, models.ErrNotFound)
	}
	if s.addresses == nil {
		return services.SubscriptionView{}, paddleUnavailableErr(op)
	}
	address, err := s.addresses.GetPaymentAddress(ctx, sub.Environment, sub.AddressID.String)
	if err != nil {
		return services.SubscriptionView{}, fmt.Errorf("services: %s: %w", op, err)
	}
	customerID := firstNonEmpty(address.CustomerID, sub.CustomerID.String)
	if customerID == "" {
		return services.SubscriptionView{}, fmt.Errorf("services: %s: %w", op, models.ErrNotFound)
	}
	if s.paddle == nil {
		return services.SubscriptionView{}, paddleUnavailableErr(op)
	}
	result, err := s.paddle.UpdateAddress(ctx, sub.Environment, customerID, sub.AddressID.String, update)
	if err != nil {
		s.logger.Warn("services: update payment address failed", zap.String("environment", sub.Environment), zap.Error(err))
		return services.SubscriptionView{}, mapPaddleMutationError(op, err, s.logger)
	}
	updated := paymentAddressFromPaddle(result, sub.Environment, customerID, sub.AddressID.String)
	if err := s.addresses.UpsertPaymentAddress(ctx, *updated); err != nil {
		s.logger.Warn("services: payment address local upsert failed", zap.String("environment", sub.Environment), zap.Error(err))
	}
	return services.SubscriptionView{
		Subscription: sub,
		Address:      updated,
	}, nil
}

const (
	maxAddressLineLength    = 1024
	maxAddressLocalityField = 200
)

func normalizeAddressUpdate(in services.UpdatePaymentAddressInput) (paddle.AddressUpdate, bool) {
	countryCode := strings.ToUpper(strings.TrimSpace(in.CountryCode))
	if !validCountryCode(countryCode) {
		return paddle.AddressUpdate{}, false
	}
	update := paddle.AddressUpdate{
		FirstLine:   strings.TrimSpace(in.FirstLine),
		SecondLine:  strings.TrimSpace(in.SecondLine),
		City:        strings.TrimSpace(in.City),
		PostalCode:  strings.TrimSpace(in.PostalCode),
		Region:      strings.TrimSpace(in.Region),
		CountryCode: countryCode,
	}
	if len([]rune(update.FirstLine)) > maxAddressLineLength ||
		len([]rune(update.SecondLine)) > maxAddressLineLength ||
		len([]rune(update.City)) > maxAddressLocalityField ||
		len([]rune(update.PostalCode)) > maxAddressLocalityField ||
		len([]rune(update.Region)) > maxAddressLocalityField {
		return paddle.AddressUpdate{}, false
	}
	return update, true
}

func validCountryCode(code string) bool {
	if len(code) != 2 {
		return false
	}
	for _, r := range code {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}

func paymentAddressFromPaddle(result paddle.Address, environment, customerID, addressID string) *paymentmodels.PaymentAddress {
	occurredAt := result.UpdatedAt
	if occurredAt.IsZero() {
		occurredAt = time.Now().UTC()
	}
	resolvedAddressID := firstNonEmpty(result.ID, addressID)
	return &paymentmodels.PaymentAddress{
		Environment:    environment,
		AddressID:      resolvedAddressID,
		CustomerID:     firstNonEmpty(result.CustomerID, customerID),
		CountryCode:    result.CountryCode,
		FirstLine:      nullableStringValue(result.FirstLine),
		SecondLine:     nullableStringValue(result.SecondLine),
		Region:         nullableStringValue(result.Region),
		City:           nullableStringValue(result.City),
		PostalCode:     nullableStringValue(result.PostalCode),
		Description:    nullableStringValue(result.Description),
		Status:         nullableStringValue(result.Status),
		LastEventID:    fmt.Sprintf("manual:address:%s:%d", resolvedAddressID, occurredAt.UnixNano()),
		LastOccurredAt: occurredAt,
	}
}

func (s *PaymentService) persistSubscription(ctx context.Context, merged *paymentmodels.PaymentSubscription, userID uuid.UUID) {
	if s.subWriter == nil {
		s.logger.Warn("services: subscription mutation write skipped", zap.String("user_id", userID.String()))
		return
	}
	now := time.Now().UTC()
	merged.LastEventID = fmt.Sprintf("manual:subscription:%s:%d", merged.SubscriptionID, now.UnixNano())
	merged.LastOccurredAt = now
	if err := s.subWriter.UpsertPaymentSubscription(ctx, *merged); err != nil {
		s.logger.Warn("services: subscription mutation local upsert failed", zap.Error(err), zap.String("user_id", userID.String()))
		return
	}
	if s.subCache != nil {
		if err := s.subCache.Invalidate(ctx, userID); err != nil {
			s.logger.Warn("services: subscription cache invalidation failed", zap.Error(err), zap.String("user_id", userID.String()))
		}
	}
}

func (s *PaymentService) loadCurrentForMutation(ctx context.Context, userID uuid.UUID, op string) (*paymentmodels.PaymentSubscription, error) {
	current, err := s.currentSubscription(ctx, userID)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, fmt.Errorf("services: %s: %w", op, models.ErrNotFound)
	}
	return current, nil
}

func mergePaddleSubscription(row paymentmodels.PaymentSubscription, result paddle.Subscription) paymentmodels.PaymentSubscription {
	merged := row
	if result.Status != "" {
		merged.Status = strings.ToLower(strings.TrimSpace(result.Status))
	}
	if result.ScheduledChange != nil {
		action := strings.ToLower(strings.TrimSpace(result.ScheduledChange.Action))
		merged.ScheduledAction = sql.NullString{String: action, Valid: action != ""}
		merged.ScheduledEffectiveAt = nullTimeValue(result.ScheduledChange.EffectiveAt)
		merged.ScheduledResumeAt = nullTimeValue(result.ScheduledChange.ResumeAt)
	} else {
		merged.ScheduledAction = sql.NullString{}
		merged.ScheduledEffectiveAt = sql.NullTime{}
		merged.ScheduledResumeAt = sql.NullTime{}
	}
	if !result.CurrentPeriodStart.IsZero() {
		merged.CurrentPeriodStart = nullTimeValue(result.CurrentPeriodStart)
	}
	if !result.CurrentPeriodEnd.IsZero() {
		merged.CurrentPeriodEnd = nullTimeValue(result.CurrentPeriodEnd)
	}
	merged.NextBilledAt = nullTimeValue(result.NextBilledAt)
	merged.CanceledAt = nullTimeValue(result.CanceledAt)
	merged.PausedAt = nullTimeValue(result.PausedAt)
	switch scheduledAction(&merged) {
	case paymentmodels.ScheduledActionCancel:
		if !merged.CancelRequestedAt.Valid {
			merged.CancelRequestedAt = nullTimeValue(time.Now().UTC())
		}
	default:
		merged.CancelRequestedAt = sql.NullTime{}
	}
	if merged.Status == paymentmodels.SubscriptionStatusCanceled && merged.CanceledAt.Valid && !merged.CancelRequestedAt.Valid {
		merged.CancelRequestedAt = merged.CanceledAt
	}
	return merged
}

func scheduledAction(sub *paymentmodels.PaymentSubscription) string {
	if sub == nil || !sub.ScheduledAction.Valid {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(sub.ScheduledAction.String))
}

func validEffectiveFrom(value services.EffectiveFrom) bool {
	return value == services.EffectiveFromNextBillingPeriod || value == services.EffectiveFromImmediately
}

func validOnResume(value services.OnResume) bool {
	return value == services.OnResumeStartNewBillingPeriod || value == services.OnResumeContinueExistingBillingPeriod
}

func effectiveString(value services.EffectiveFrom) string {
	if value == services.EffectiveFromImmediately {
		return paddle.EffectiveImmediately
	}
	return paddle.EffectiveNextBillingPeriod
}

func onResumeString(value services.OnResume) string {
	if value == services.OnResumeContinueExistingBillingPeriod {
		return paddle.OnResumeContinueExistingBillingPeriod
	}
	return paddle.OnResumeStartNewBillingPeriod
}

func lockedErr(op string) error {
	return fmt.Errorf("services: %s: %w", op, ErrSubscriptionLocked)
}

func invalidErr(op string) error {
	return fmt.Errorf("services: %s: %w", op, services.ErrInvalidInput)
}

func paddleUnavailableErr(op string) error {
	return fmt.Errorf("services: %s: %w", op, models.ErrUnavailable)
}

func mapPaddleMutationError(op string, err error, logger *zap.Logger) error {
	if logger == nil {
		logger = zap.NewNop()
	}
	logger.Warn("services: paddle mutation failed", zap.String("op", op), zap.Error(err))
	switch {
	case errors.Is(err, models.ErrInvalidArgument):
		return fmt.Errorf("services: %s: %w: %w", op, services.ErrInvalidInput, err)
	case errors.Is(err, models.ErrConflict), errors.Is(err, models.ErrNotFound):
		return fmt.Errorf("services: %s: %w: %w", op, ErrSubscriptionLocked, err)
	default:
		return fmt.Errorf("services: %s: %w: %w", op, models.ErrUnavailable, err)
	}
}
