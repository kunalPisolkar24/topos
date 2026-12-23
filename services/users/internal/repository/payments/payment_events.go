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

func (r *PaymentStore) CreatePaymentEvent(ctx context.Context, event paymentmodels.PaymentEvent) (bool, error) {
	inserted, err := r.queries.CreatePaymentEvent(ctx, sqlc.CreatePaymentEventParams{
		EventID:        event.EventID,
		Environment:    event.Environment,
		EventType:      event.EventType,
		OccurredAt:     pgutil.Timestamp(event.OccurredAt),
		NotificationID: pgutil.Text(event.NotificationID),
		Source:         event.Source,
		Status:         event.Status,
		UserID:         pgutil.UUIDValue(event.UserID),
		CustomerID:     pgutil.Text(event.CustomerID),
		SubscriptionID: pgutil.Text(event.SubscriptionID),
		TransactionID:  pgutil.Text(event.TransactionID),
		Payload:        event.Payload,
	})
	if err != nil {
		return false, pgutil.Wrap("create payment event", err, nil, nil)
	}
	return inserted, nil
}

func (r *PaymentStore) GetPaymentEvent(ctx context.Context, eventID string) (paymentmodels.PaymentEvent, error) {
	row, err := r.queries.GetPaymentEvent(ctx, eventID)
	if err != nil {
		return paymentmodels.PaymentEvent{}, pgutil.Wrap("get payment event", err, models.ErrNotFound, nil)
	}
	return paymentEventFrom(
		row.EventID, row.Environment, row.EventType, row.OccurredAt,
		row.NotificationID, row.Source, row.UserID,
		row.CustomerID, row.SubscriptionID, row.TransactionID, row.Payload,
		row.Status, row.Attempts, row.NextAttemptAt, row.ClaimedAt,
		row.LastError, row.AppliedAt, row.CreatedAt, row.UpdatedAt,
	), nil
}

func (r *PaymentStore) ClaimPaymentEvents(ctx context.Context, limit int, lease time.Duration) ([]paymentmodels.PaymentEvent, error) {
	rows, err := r.queries.ClaimPaymentEvents(ctx, sqlc.ClaimPaymentEventsParams{
		BatchLimit: int32(limit),
		Lease:      pgutil.Interval(lease),
	})
	if err != nil {
		return nil, pgutil.Wrap("claim payment events", err, nil, nil)
	}
	events := make([]paymentmodels.PaymentEvent, 0, len(rows))
	for _, row := range rows {
		events = append(events, paymentEventFrom(
			row.EventID, row.Environment, row.EventType, row.OccurredAt,
			row.NotificationID, row.Source, row.UserID,
			row.CustomerID, row.SubscriptionID, row.TransactionID, row.Payload,
			row.Status, row.Attempts, row.NextAttemptAt, row.ClaimedAt,
			row.LastError, row.AppliedAt, row.CreatedAt, row.UpdatedAt,
		))
	}
	return events, nil
}

func (r *PaymentStore) MarkPaymentEventApplied(ctx context.Context, eventID string, appliedAt time.Time) error {
	return pgutil.Wrap("mark payment event applied", r.queries.MarkPaymentEventApplied(ctx, sqlc.MarkPaymentEventAppliedParams{
		EventID:   eventID,
		AppliedAt: pgutil.Timestamp(appliedAt),
	}), nil, nil)
}

func (r *PaymentStore) MarkPaymentEventFailed(ctx context.Context, eventID, failure string, nextAttemptAt time.Time) error {
	return pgutil.Wrap("mark payment event failed", r.queries.MarkPaymentEventFailed(ctx, sqlc.MarkPaymentEventFailedParams{
		EventID:       eventID,
		Failure:       failure,
		NextAttemptAt: pgutil.Timestamp(nextAttemptAt),
	}), nil, nil)
}

func (r *PaymentStore) SetPaymentEventStatus(ctx context.Context, eventID, status, reason string) error {
	return pgutil.Wrap("set payment event status", r.queries.SetPaymentEventStatus(ctx, sqlc.SetPaymentEventStatusParams{
		EventID:     eventID,
		EventStatus: status,
		Reason:      reason,
	}), nil, nil)
}

func (r *PaymentStore) ReleasePaymentEvent(ctx context.Context, eventID string) error {
	return pgutil.Wrap("release payment event", r.queries.ReleasePaymentEvent(ctx, eventID), nil, nil)
}

func (r *PaymentStore) CleanupPaymentEvents(ctx context.Context, olderThan time.Duration, limit int) (int, error) {
	deleted, err := r.queries.CleanupPaymentEvents(ctx, sqlc.CleanupPaymentEventsParams{
		OlderThan:  pgutil.Interval(olderThan),
		BatchLimit: int32(limit),
	})
	if err != nil {
		return 0, pgutil.Wrap("cleanup payment events", err, nil, nil)
	}
	return int(deleted), nil
}

func paymentEventFrom(
	eventID, environment, eventType string,
	occurredAt pgtype.Timestamptz,
	notificationID, source string,
	userID uuid.UUID,
	customerID, subscriptionID, transactionID string,
	payload []byte,
	status string,
	attempts int32,
	nextAttemptAt, claimedAt pgtype.Timestamptz,
	lastError string,
	appliedAt, createdAt, updatedAt pgtype.Timestamptz,
) paymentmodels.PaymentEvent {
	return paymentmodels.PaymentEvent{
		EventID:        eventID,
		Environment:    environment,
		EventType:      eventType,
		OccurredAt:     occurredAt.Time,
		NotificationID: pgutil.NullString(notificationID),
		Source:         source,
		UserID:         pgutil.NullableUUID(userID),
		CustomerID:     pgutil.NullString(customerID),
		SubscriptionID: pgutil.NullString(subscriptionID),
		TransactionID:  pgutil.NullString(transactionID),
		Payload:        payload,
		Status:         status,
		Attempts:       int(attempts),
		NextAttemptAt:  nextAttemptAt.Time,
		ClaimedAt:      pgutil.NullTime(claimedAt),
		LastError:      pgutil.NullString(lastError),
		AppliedAt:      pgutil.NullTime(appliedAt),
		CreatedAt:      createdAt.Time,
		UpdatedAt:      updatedAt.Time,
	}
}
