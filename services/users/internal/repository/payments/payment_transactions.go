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

func (r *PaymentStore) UpsertPaymentTransaction(ctx context.Context, transaction paymentmodels.PaymentTransaction) error {
	err := r.queries.UpsertPaymentTransaction(ctx, sqlc.UpsertPaymentTransactionParams{
		Environment:    transaction.Environment,
		TransactionID:  transaction.TransactionID,
		UserID:         pgutil.UUIDValue(transaction.UserID),
		SubscriptionID: pgutil.Text(transaction.SubscriptionID),
		CustomerID:     pgutil.Text(transaction.CustomerID),
		AddressID:      pgutil.Text(transaction.AddressID),
		Status:         transaction.Status,
		Origin:         pgutil.Text(transaction.Origin),
		InvoiceNumber:  pgutil.Text(transaction.InvoiceNumber),
		CurrencyCode:   transaction.CurrencyCode,
		SubtotalMinor:  transaction.SubtotalMinor,
		DiscountMinor:  transaction.DiscountMinor,
		TaxMinor:       transaction.TaxMinor,
		TotalMinor:     transaction.TotalMinor,
		BilledAt:       pgutil.NullableTimestamp(transaction.BilledAt),
		LastEventID:    transaction.LastEventID,
		LastOccurredAt: pgutil.Timestamp(transaction.LastOccurredAt),
	})
	return pgutil.Wrap("upsert payment transaction", err, models.ErrNotFound, nil)
}

func (r *PaymentStore) GetPaymentTransaction(ctx context.Context, environment, transactionID string) (paymentmodels.PaymentTransaction, error) {
	row, err := r.queries.GetPaymentTransaction(ctx, sqlc.GetPaymentTransactionParams{
		Environment:   environment,
		TransactionID: transactionID,
	})
	if err != nil {
		return paymentmodels.PaymentTransaction{}, pgutil.Wrap("get payment transaction", err, models.ErrNotFound, nil)
	}
	return paymentTransactionFrom(
		row.Environment, row.TransactionID, row.UserID,
		row.SubscriptionID, row.CustomerID, row.AddressID, row.Status,
		row.Origin, row.InvoiceNumber, row.CurrencyCode,
		row.SubtotalMinor, row.DiscountMinor, row.TaxMinor, row.TotalMinor,
		row.BilledAt, row.LastEventID, row.LastOccurredAt, row.CreatedAt, row.UpdatedAt,
	), nil
}

func (r *PaymentStore) ListPaymentTransactionsForUser(ctx context.Context, userID uuid.UUID, filter paymentmodels.TransactionFilter) ([]paymentmodels.PaymentTransaction, int64, error) {
	statuses := filter.Statuses
	if statuses == nil {
		statuses = []string{}
	}
	total, err := r.queries.CountPaymentTransactionsForUser(ctx, sqlc.CountPaymentTransactionsForUserParams{
		UserID:          userID,
		Environment:     filter.Environment,
		Statuses:        statuses,
		BilledFrom:      pgutil.NullableTimestamp(filter.BilledFrom),
		BilledTo:        pgutil.NullableTimestamp(filter.BilledTo),
		InvoiceContains: filter.InvoiceContains,
	})
	if err != nil {
		return nil, 0, pgutil.Wrap("count payment transactions for user", err, nil, nil)
	}
	rows, err := r.queries.ListPaymentTransactionsForUser(ctx, sqlc.ListPaymentTransactionsForUserParams{
		UserID:          userID,
		Environment:     filter.Environment,
		Statuses:        statuses,
		BilledFrom:      pgutil.NullableTimestamp(filter.BilledFrom),
		BilledTo:        pgutil.NullableTimestamp(filter.BilledTo),
		InvoiceContains: filter.InvoiceContains,
		RowOffset:       int32(filter.Offset),
		PageLimit:       int32(filter.Limit),
	})
	if err != nil {
		return nil, 0, pgutil.Wrap("list payment transactions for user", err, nil, nil)
	}
	transactions := make([]paymentmodels.PaymentTransaction, 0, len(rows))
	for _, row := range rows {
		transactions = append(transactions, paymentTransactionFrom(
			row.Environment, row.TransactionID, row.UserID,
			row.SubscriptionID, row.CustomerID, row.AddressID, row.Status,
			row.Origin, row.InvoiceNumber, row.CurrencyCode,
			row.SubtotalMinor, row.DiscountMinor, row.TaxMinor, row.TotalMinor,
			row.BilledAt, row.LastEventID, row.LastOccurredAt, row.CreatedAt, row.UpdatedAt,
		))
	}
	return transactions, total, nil
}

func paymentTransactionFrom(
	environment, transactionID string,
	userID uuid.UUID,
	subscriptionID, customerID, addressID, status, origin, invoiceNumber, currencyCode string,
	subtotalMinor, discountMinor, taxMinor, totalMinor int64,
	billedAt pgtype.Timestamptz,
	lastEventID string,
	lastOccurredAt, createdAt, updatedAt pgtype.Timestamptz,
) paymentmodels.PaymentTransaction {
	return paymentmodels.PaymentTransaction{
		Environment:    environment,
		TransactionID:  transactionID,
		UserID:         pgutil.NullableUUID(userID),
		SubscriptionID: pgutil.NullString(subscriptionID),
		CustomerID:     pgutil.NullString(customerID),
		AddressID:      pgutil.NullString(addressID),
		Status:         status,
		Origin:         pgutil.NullString(origin),
		InvoiceNumber:  pgutil.NullString(invoiceNumber),
		CurrencyCode:   currencyCode,
		SubtotalMinor:  subtotalMinor,
		DiscountMinor:  discountMinor,
		TaxMinor:       taxMinor,
		TotalMinor:     totalMinor,
		BilledAt:       pgutil.NullTime(billedAt),
		LastEventID:    lastEventID,
		LastOccurredAt: lastOccurredAt.Time,
		CreatedAt:      createdAt.Time,
		UpdatedAt:      updatedAt.Time,
	}
}
