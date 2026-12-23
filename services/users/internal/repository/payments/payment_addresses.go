package payments

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	paymentmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/payments"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/db/sqlc"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/repository/pgutil"
)

func (r *PaymentStore) UpsertPaymentAddress(ctx context.Context, address paymentmodels.PaymentAddress) error {
	err := r.queries.UpsertPaymentAddress(ctx, sqlc.UpsertPaymentAddressParams{
		Environment:    address.Environment,
		AddressID:      address.AddressID,
		CustomerID:     address.CustomerID,
		CountryCode:    address.CountryCode,
		FirstLine:      pgutil.Text(address.FirstLine),
		SecondLine:     pgutil.Text(address.SecondLine),
		Region:         pgutil.Text(address.Region),
		City:           pgutil.Text(address.City),
		PostalCode:     pgutil.Text(address.PostalCode),
		Description:    pgutil.Text(address.Description),
		Status:         pgutil.Text(address.Status),
		LastEventID:    address.LastEventID,
		LastOccurredAt: pgutil.Timestamp(address.LastOccurredAt),
	})
	return pgutil.Wrap("upsert payment address", err, models.ErrNotFound, nil)
}

func (r *PaymentStore) GetPaymentAddress(ctx context.Context, environment, addressID string) (paymentmodels.PaymentAddress, error) {
	row, err := r.queries.GetPaymentAddress(ctx, sqlc.GetPaymentAddressParams{
		Environment: environment,
		AddressID:   addressID,
	})
	if err != nil {
		return paymentmodels.PaymentAddress{}, pgutil.Wrap("get payment address", err, models.ErrNotFound, nil)
	}
	return paymentAddressFrom(
		row.Environment, row.AddressID, row.CustomerID, row.CountryCode,
		row.FirstLine, row.SecondLine,
		row.Region, row.City, row.PostalCode, row.Description, row.Status,
		row.LastEventID, row.LastOccurredAt, row.CreatedAt, row.UpdatedAt,
	), nil
}

func paymentAddressFrom(
	environment, addressID, customerID, countryCode string,
	firstLine, secondLine string,
	region, city, postalCode, description, status, lastEventID string,
	lastOccurredAt, createdAt, updatedAt pgtype.Timestamptz,
) paymentmodels.PaymentAddress {
	return paymentmodels.PaymentAddress{
		Environment:    environment,
		AddressID:      addressID,
		CustomerID:     customerID,
		CountryCode:    countryCode,
		FirstLine:      pgutil.NullString(firstLine),
		SecondLine:     pgutil.NullString(secondLine),
		Region:         pgutil.NullString(region),
		City:           pgutil.NullString(city),
		PostalCode:     pgutil.NullString(postalCode),
		Description:    pgutil.NullString(description),
		Status:         pgutil.NullString(status),
		LastEventID:    lastEventID,
		LastOccurredAt: lastOccurredAt.Time,
		CreatedAt:      createdAt.Time,
		UpdatedAt:      updatedAt.Time,
	}
}
