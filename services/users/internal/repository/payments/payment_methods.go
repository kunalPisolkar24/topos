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

func (r *PaymentStore) UpsertPaymentMethod(ctx context.Context, method paymentmodels.PaymentMethod) error {
	err := r.queries.UpsertPaymentMethod(ctx, sqlc.UpsertPaymentMethodParams{
		Environment:     method.Environment,
		PaymentMethodID: method.PaymentMethodID,
		CustomerID:      method.CustomerID,
		AddressID:       pgutil.Text(method.AddressID),
		Type:            method.Type,
		Brand:           pgutil.Text(method.Brand),
		Last4:           pgutil.Text(method.Last4),
		ExpiryMonth:     method.ExpiryMonth,
		ExpiryYear:      method.ExpiryYear,
		PaypalEmail:     pgutil.Text(method.PaypalEmail),
		Origin:          pgutil.Text(method.Origin),
		Status:          method.Status,
		SavedAt:         pgutil.NullableTimestamp(method.SavedAt),
		LastEventID:     method.LastEventID,
		LastOccurredAt:  pgutil.Timestamp(method.LastOccurredAt),
	})
	return pgutil.Wrap("upsert payment method", err, models.ErrNotFound, nil)
}

func (r *PaymentStore) GetPaymentMethod(ctx context.Context, environment, paymentMethodID string) (paymentmodels.PaymentMethod, error) {
	row, err := r.queries.GetPaymentMethod(ctx, sqlc.GetPaymentMethodParams{
		Environment:     environment,
		PaymentMethodID: paymentMethodID,
	})
	if err != nil {
		return paymentmodels.PaymentMethod{}, pgutil.Wrap("get payment method", err, models.ErrNotFound, nil)
	}
	return paymentMethodFrom(
		row.Environment, row.PaymentMethodID, row.CustomerID, row.AddressID, row.Type,
		row.Brand, row.Last4, row.ExpiryMonth, row.ExpiryYear, row.PaypalEmail, row.Origin,
		row.Status, row.SavedAt, row.LastEventID, row.LastOccurredAt, row.CreatedAt, row.UpdatedAt,
	), nil
}

func (r *PaymentStore) ListPaymentMethodsForUser(ctx context.Context, userID uuid.UUID, environment string) ([]paymentmodels.PaymentMethod, error) {
	rows, err := r.queries.ListPaymentMethodsForUser(ctx, sqlc.ListPaymentMethodsForUserParams{
		UserID:      userID,
		Environment: environment,
	})
	if err != nil {
		return nil, pgutil.Wrap("list payment methods for user", err, nil, nil)
	}
	methods := make([]paymentmodels.PaymentMethod, 0, len(rows))
	for _, row := range rows {
		methods = append(methods, paymentMethodFrom(
			row.Environment, row.PaymentMethodID, row.CustomerID, row.AddressID, row.Type,
			row.Brand, row.Last4, row.ExpiryMonth, row.ExpiryYear, row.PaypalEmail, row.Origin,
			row.Status, row.SavedAt, row.LastEventID, row.LastOccurredAt, row.CreatedAt, row.UpdatedAt,
		))
	}
	return methods, nil
}

func paymentMethodFrom(
	environment, paymentMethodID, customerID, addressID, typ string,
	brand, last4 string, expiryMonth, expiryYear int32, paypalEmail, origin string,
	status string, savedAt pgtype.Timestamptz, lastEventID string,
	lastOccurredAt, createdAt, updatedAt pgtype.Timestamptz,
) paymentmodels.PaymentMethod {
	return paymentmodels.PaymentMethod{
		Environment:     environment,
		PaymentMethodID: paymentMethodID,
		CustomerID:      customerID,
		AddressID:       pgutil.NullString(addressID),
		Type:            typ,
		Brand:           pgutil.NullString(brand),
		Last4:           pgutil.NullString(last4),
		ExpiryMonth:     expiryMonth,
		ExpiryYear:      expiryYear,
		PaypalEmail:     pgutil.NullString(paypalEmail),
		Origin:          pgutil.NullString(origin),
		Status:          status,
		SavedAt:         pgutil.NullTime(savedAt),
		LastEventID:     lastEventID,
		LastOccurredAt:  lastOccurredAt.Time,
		CreatedAt:       createdAt.Time,
		UpdatedAt:       updatedAt.Time,
	}
}
