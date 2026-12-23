package payments

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	paymentmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/payments"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/db/sqlc"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/repository/pgutil"
)

func (r *PaymentStore) UpsertPaymentCustomer(ctx context.Context, customer paymentmodels.PaymentCustomer) error {
	err := r.queries.UpsertPaymentCustomer(ctx, sqlc.UpsertPaymentCustomerParams{
		Environment:    customer.Environment,
		CustomerID:     customer.CustomerID,
		UserID:         customer.UserID,
		Email:          pgutil.Text(customer.Email),
		Status:         pgutil.Text(customer.Status),
		LastEventID:    customer.LastEventID,
		LastOccurredAt: pgutil.Timestamp(customer.LastOccurredAt),
	})
	return pgutil.Wrap("upsert payment customer", err, models.ErrNotFound, models.ErrConflict)
}

func (r *PaymentStore) GetPaymentCustomer(ctx context.Context, environment, customerID string) (paymentmodels.PaymentCustomer, error) {
	row, err := r.queries.GetPaymentCustomer(ctx, sqlc.GetPaymentCustomerParams{
		Environment: environment,
		CustomerID:  customerID,
	})
	if err != nil {
		return paymentmodels.PaymentCustomer{}, pgutil.Wrap("get payment customer", err, models.ErrNotFound, nil)
	}
	return paymentCustomerFrom(
		row.Environment, row.CustomerID, row.UserID, row.Email, row.Status,
		row.LastEventID, row.LastOccurredAt, row.CreatedAt, row.UpdatedAt,
	), nil
}

func paymentCustomerFrom(
	environment, customerID string,
	userID uuid.UUID,
	email, status, lastEventID string,
	lastOccurredAt, createdAt, updatedAt pgtype.Timestamptz,
) paymentmodels.PaymentCustomer {
	return paymentmodels.PaymentCustomer{
		Environment:    environment,
		CustomerID:     customerID,
		UserID:         userID,
		Email:          pgutil.NullString(email),
		Status:         pgutil.NullString(status),
		LastEventID:    lastEventID,
		LastOccurredAt: lastOccurredAt.Time,
		CreatedAt:      createdAt.Time,
		UpdatedAt:      updatedAt.Time,
	}
}
