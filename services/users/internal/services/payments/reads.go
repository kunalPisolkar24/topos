package payments

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	paymentmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/payments"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/paddle"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
)

func (s *PaymentService) GetSubscription(ctx context.Context, userID uuid.UUID) (services.SubscriptionView, error) {
	current, err := s.currentSubscription(ctx, userID)
	if err != nil {
		return services.SubscriptionView{}, err
	}
	return s.subscriptionView(ctx, current), nil
}

func (s *PaymentService) currentSubscription(ctx context.Context, userID uuid.UUID) (*paymentmodels.PaymentSubscription, error) {
	subscriptions, err := s.subscriptions.ListPaymentSubscriptionsForUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("services: get subscription: %w", err)
	}
	if len(subscriptions) == 0 {
		return nil, nil
	}
	sorted := make([]paymentmodels.PaymentSubscription, len(subscriptions))
	copy(sorted, subscriptions)
	sort.SliceStable(sorted, func(i, j int) bool {
		return sorted[i].LastOccurredAt.After(sorted[j].LastOccurredAt)
	})
	current := sorted[0]
	now := time.Now().UTC()
	for _, sub := range sorted {
		if sub.Entitled(s.environment, now) {
			current = sub
			break
		}
	}
	return &current, nil
}

func (s *PaymentService) subscriptionView(ctx context.Context, current *paymentmodels.PaymentSubscription) services.SubscriptionView {
	if current == nil {
		return services.SubscriptionView{}
	}
	view := services.SubscriptionView{Subscription: current}
	if current.AddressID.Valid && current.AddressID.String != "" && s.addresses != nil {
		address, err := s.addresses.GetPaymentAddress(ctx, current.Environment, current.AddressID.String)
		if err != nil {
			s.logger.Warn("services: subscription address read failed", zap.Error(err), zap.String("address_id", current.AddressID.String))
		} else {
			view.Address = &address
		}
	}
	return view
}

func (s *PaymentService) ListTransactions(ctx context.Context, userID uuid.UUID, filter paymentmodels.TransactionFilter) ([]paymentmodels.PaymentTransaction, int64, int, int, error) {
	normalized, err := normalizeTransactionFilter(filter)
	if err != nil {
		return nil, 0, 0, 0, err
	}
	rows, total, err := s.transactions.ListPaymentTransactionsForUser(ctx, userID, normalized)
	if err != nil {
		return nil, 0, 0, 0, fmt.Errorf("services: list transactions: %w", err)
	}
	return rows, total, normalized.Offset, normalized.Limit, nil
}

func normalizeTransactionFilter(filter paymentmodels.TransactionFilter) (paymentmodels.TransactionFilter, error) {
	if filter.Offset < 0 {
		return filter, services.ErrInvalidInput
	}
	if filter.Environment != "" && filter.Environment != "sandbox" && filter.Environment != "production" {
		return filter, services.ErrInvalidInput
	}
	if filter.BilledFrom.Valid && filter.BilledTo.Valid && !filter.BilledFrom.Time.Before(filter.BilledTo.Time) {
		return filter, services.ErrInvalidInput
	}
	filter.InvoiceContains = escapeLike(strings.TrimSpace(filter.InvoiceContains))
	if len(filter.InvoiceContains) > maxInvoiceContainsLength {
		return filter, services.ErrInvalidInput
	}
	if len(filter.Statuses) == 0 {
		filter.Statuses = append([]string(nil), visibleTransactionStatuses...)
	} else {
		seen := make(map[string]bool)
		statuses := make([]string, 0, len(filter.Statuses))
		for _, status := range filter.Statuses {
			normalized := strings.ToLower(strings.TrimSpace(status))
			if normalized == "" {
				continue
			}
			if !knownTransactionStatuses[normalized] {
				return filter, services.ErrInvalidInput
			}
			if !seen[normalized] {
				seen[normalized] = true
				statuses = append(statuses, normalized)
			}
		}
		if len(statuses) == 0 {
			statuses = append([]string(nil), visibleTransactionStatuses...)
		}
		filter.Statuses = statuses
	}
	if filter.Limit <= 0 {
		filter.Limit = defaultTransactionPageSize
	}
	if filter.Limit > maxTransactionPageSize {
		filter.Limit = maxTransactionPageSize
	}
	return filter, nil
}

func escapeLike(value string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return replacer.Replace(value)
}

func InvoiceAvailable(transaction paymentmodels.PaymentTransaction) bool {
	if !transaction.InvoiceNumber.Valid || transaction.InvoiceNumber.String == "" {
		return false
	}
	if transaction.TotalMinor <= 0 {
		return false
	}
	return transaction.Status == "completed" || transaction.Status == "billed"
}

func (s *PaymentService) ListPaymentMethods(ctx context.Context, userID uuid.UUID, environment string) ([]paymentmodels.PaymentMethod, error) {
	if environment != "" && environment != "sandbox" && environment != "production" {
		return nil, services.ErrInvalidInput
	}
	methods, err := s.methods.ListPaymentMethodsForUser(ctx, userID, environment)
	if err != nil {
		return nil, fmt.Errorf("services: list payment methods: %w", err)
	}
	return methods, nil
}

func (s *PaymentService) GetInvoiceURL(ctx context.Context, userID uuid.UUID, transactionID, environment string) (paddle.InvoiceURL, error) {
	transactionID = strings.TrimSpace(transactionID)
	if transactionID == "" {
		return paddle.InvoiceURL{}, services.ErrInvalidInput
	}
	if environment != "" && environment != "sandbox" && environment != "production" {
		return paddle.InvoiceURL{}, services.ErrInvalidInput
	}
	environments := []string{environment}
	if environment == "" {
		environments = []string{"production", "sandbox"}
	}
	var transaction *paymentmodels.PaymentTransaction
	for _, env := range environments {
		row, err := s.transactions.GetPaymentTransaction(ctx, env, transactionID)
		if err != nil {
			if errors.Is(err, models.ErrNotFound) {
				continue
			}
			return paddle.InvoiceURL{}, fmt.Errorf("services: get transaction invoice: %w", err)
		}
		found := row
		transaction = &found
		break
	}
	if transaction == nil {
		return paddle.InvoiceURL{}, models.ErrNotFound
	}
	if transaction.UserID == nil || *transaction.UserID != userID {
		return paddle.InvoiceURL{}, models.ErrNotFound
	}
	if !InvoiceAvailable(*transaction) {
		return paddle.InvoiceURL{}, ErrInvoiceUnavailable
	}
	if s.paddle == nil {
		return paddle.InvoiceURL{}, models.ErrUnavailable
	}
	invoice, err := s.paddle.GetInvoiceURL(ctx, transaction.Environment, transactionID)
	if err != nil {
		return paddle.InvoiceURL{}, mapPaddleError(err)
	}
	return invoice, nil
}

func mapPaddleError(err error) error {
	switch {
	case errors.Is(err, models.ErrNotFound):
		return models.ErrNotFound
	case errors.Is(err, models.ErrConflict):
		return ErrInvoiceUnavailable
	case errors.Is(err, models.ErrUnavailable):
		return models.ErrUnavailable
	case connect.CodeOf(err) == connect.CodeUnavailable:
		return models.ErrUnavailable
	default:
		return fmt.Errorf("services: paddle request: %w: %w", models.ErrUnavailable, err)
	}
}
