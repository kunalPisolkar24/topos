package payments

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	paymentmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/payments"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/db/sqlc"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/repository/pgutil"
)

func (r *PaymentStore) UpsertPaymentSubscription(ctx context.Context, subscription paymentmodels.PaymentSubscription) error {
	err := r.queries.UpsertPaymentSubscription(ctx, sqlc.UpsertPaymentSubscriptionParams{
		Environment:          subscription.Environment,
		SubscriptionID:       subscription.SubscriptionID,
		UserID:               subscription.UserID,
		CustomerID:           pgutil.Text(subscription.CustomerID),
		AddressID:            pgutil.Text(subscription.AddressID),
		Status:               subscription.Status,
		PriceID:              pgutil.Text(subscription.PriceID),
		CurrencyCode:         pgutil.Text(subscription.CurrencyCode),
		ScheduledAction:      pgutil.Text(subscription.ScheduledAction),
		ScheduledEffectiveAt: pgutil.NullableTimestamp(subscription.ScheduledEffectiveAt),
		ScheduledResumeAt:    pgutil.NullableTimestamp(subscription.ScheduledResumeAt),
		CancelRequestedAt:    pgutil.NullableTimestamp(subscription.CancelRequestedAt),
		CurrentPeriodStart:   pgutil.NullableTimestamp(subscription.CurrentPeriodStart),
		CurrentPeriodEnd:     pgutil.NullableTimestamp(subscription.CurrentPeriodEnd),
		NextBilledAt:         pgutil.NullableTimestamp(subscription.NextBilledAt),
		CanceledAt:           pgutil.NullableTimestamp(subscription.CanceledAt),
		PausedAt:             pgutil.NullableTimestamp(subscription.PausedAt),
		StartedAt:            pgutil.NullableTimestamp(subscription.StartedAt),
		LastEventID:          subscription.LastEventID,
		LastOccurredAt:       pgutil.Timestamp(subscription.LastOccurredAt),
	})
	return pgutil.Wrap("upsert payment subscription", err, models.ErrNotFound, nil)
}

func (r *PaymentStore) GetPaymentSubscription(ctx context.Context, environment, subscriptionID string) (paymentmodels.PaymentSubscription, error) {
	row, err := r.queries.GetPaymentSubscription(ctx, sqlc.GetPaymentSubscriptionParams{
		Environment:    environment,
		SubscriptionID: subscriptionID,
	})
	if err != nil {
		return paymentmodels.PaymentSubscription{}, pgutil.Wrap("get payment subscription", err, models.ErrNotFound, nil)
	}
	return paymentSubscriptionFrom(
		row.Environment, row.SubscriptionID, row.UserID,
		row.CustomerID, row.AddressID, row.Status,
		row.PriceID, row.CurrencyCode, row.ScheduledAction,
		row.ScheduledEffectiveAt, row.ScheduledResumeAt, row.CancelRequestedAt, row.CurrentPeriodStart,
		row.CurrentPeriodEnd, row.NextBilledAt, row.CanceledAt, row.PausedAt, row.StartedAt,
		row.LastEventID, row.LastOccurredAt, row.CreatedAt, row.UpdatedAt,
	), nil
}

func (r *PaymentStore) ListPaymentSubscriptionsForUser(ctx context.Context, userID uuid.UUID) ([]paymentmodels.PaymentSubscription, error) {
	rows, err := r.queries.ListPaymentSubscriptionsForUser(ctx, userID)
	if err != nil {
		return nil, pgutil.Wrap("list payment subscriptions for user", err, nil, nil)
	}
	subscriptions := make([]paymentmodels.PaymentSubscription, 0, len(rows))
	for _, row := range rows {
		subscriptions = append(subscriptions, paymentSubscriptionFrom(
			row.Environment, row.SubscriptionID, row.UserID,
			row.CustomerID, row.AddressID, row.Status,
			row.PriceID, row.CurrencyCode, row.ScheduledAction,
			row.ScheduledEffectiveAt, row.ScheduledResumeAt, row.CancelRequestedAt, row.CurrentPeriodStart,
			row.CurrentPeriodEnd, row.NextBilledAt, row.CanceledAt, row.PausedAt, row.StartedAt,
			row.LastEventID, row.LastOccurredAt, row.CreatedAt, row.UpdatedAt,
		))
	}
	return subscriptions, nil
}

func (r *PaymentStore) ListDuePaymentSubscriptions(ctx context.Context, environment string, sweepTime time.Time, limit int) ([]paymentmodels.PaymentSubscription, error) {
	rows, err := r.queries.ListDuePaymentSubscriptions(ctx, sqlc.ListDuePaymentSubscriptionsParams{
		Environment: environment,
		SweepTime:   pgutil.Timestamp(sweepTime),
		BatchLimit:  int32(limit),
	})
	if err != nil {
		return nil, pgutil.Wrap("list due payment subscriptions", err, nil, nil)
	}
	subscriptions := make([]paymentmodels.PaymentSubscription, 0, len(rows))
	for _, row := range rows {
		subscriptions = append(subscriptions, paymentSubscriptionFrom(
			row.Environment, row.SubscriptionID, row.UserID,
			row.CustomerID, row.AddressID, row.Status,
			row.PriceID, row.CurrencyCode, row.ScheduledAction,
			row.ScheduledEffectiveAt, row.ScheduledResumeAt, row.CancelRequestedAt, row.CurrentPeriodStart,
			row.CurrentPeriodEnd, row.NextBilledAt, row.CanceledAt, row.PausedAt, row.StartedAt,
			row.LastEventID, row.LastOccurredAt, row.CreatedAt, row.UpdatedAt,
		))
	}
	return subscriptions, nil
}

func (r *PaymentStore) SweepCancelPaymentSubscription(ctx context.Context, environment, subscriptionID string, sweepTime time.Time) (bool, error) {
	canceled, err := r.queries.SweepCancelPaymentSubscription(ctx, sqlc.SweepCancelPaymentSubscriptionParams{
		Environment:    environment,
		SubscriptionID: subscriptionID,
		SweepTime:      pgutil.Timestamp(sweepTime),
	})
	if err != nil {
		return false, pgutil.Wrap("sweep cancel payment subscription", err, nil, nil)
	}
	return canceled, nil
}

func paymentSubscriptionFrom(
	environment, subscriptionID string,
	userID uuid.UUID,
	customerID, addressID, status, priceID, currencyCode, scheduledAction string,
	scheduledEffectiveAt, scheduledResumeAt, cancelRequestedAt, currentPeriodStart, currentPeriodEnd,
	nextBilledAt, canceledAt, pausedAt, startedAt pgtype.Timestamptz,
	lastEventID string,
	lastOccurredAt, createdAt, updatedAt pgtype.Timestamptz,
) paymentmodels.PaymentSubscription {
	return paymentmodels.PaymentSubscription{
		Environment:          environment,
		SubscriptionID:       subscriptionID,
		UserID:               userID,
		CustomerID:           pgutil.NullString(customerID),
		AddressID:            pgutil.NullString(addressID),
		Status:               status,
		PriceID:              pgutil.NullString(priceID),
		CurrencyCode:         pgutil.NullString(currencyCode),
		ScheduledAction:      pgutil.NullString(scheduledAction),
		ScheduledEffectiveAt: pgutil.NullTime(scheduledEffectiveAt),
		ScheduledResumeAt:    pgutil.NullTime(scheduledResumeAt),
		CancelRequestedAt:    pgutil.NullTime(cancelRequestedAt),
		CurrentPeriodStart:   pgutil.NullTime(currentPeriodStart),
		CurrentPeriodEnd:     pgutil.NullTime(currentPeriodEnd),
		NextBilledAt:         pgutil.NullTime(nextBilledAt),
		CanceledAt:           pgutil.NullTime(canceledAt),
		PausedAt:             pgutil.NullTime(pausedAt),
		StartedAt:            pgutil.NullTime(startedAt),
		LastEventID:          lastEventID,
		LastOccurredAt:       lastOccurredAt.Time,
		CreatedAt:            createdAt.Time,
		UpdatedAt:            updatedAt.Time,
	}
}
