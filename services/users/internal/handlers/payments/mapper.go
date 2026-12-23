package payments

import (
	"database/sql"

	"google.golang.org/protobuf/types/known/timestamppb"

	paymentmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/payments"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
	paymentsvc "github.com/kunalPisolkar24/detectAI/services/users/internal/services/payments"
)

func nullTimeProto(value sql.NullTime) *timestamppb.Timestamp {
	if !value.Valid {
		return nil
	}
	return timestamppb.New(value.Time)
}

func subscriptionProto(view services.SubscriptionView) *Subscription {
	if view.Subscription == nil {
		return nil
	}
	sub := view.Subscription
	return &Subscription{
		Id:                   sub.SubscriptionID,
		Status:               sub.Status,
		PriceId:              sub.PriceID.String,
		CustomerId:           sub.CustomerID.String,
		AddressId:            sub.AddressID.String,
		Environment:          sub.Environment,
		CurrencyCode:         sub.CurrencyCode.String,
		CurrentPeriodStart:   nullTimeProto(sub.CurrentPeriodStart),
		CurrentPeriodEnd:     nullTimeProto(sub.CurrentPeriodEnd),
		NextBilledAt:         nullTimeProto(sub.NextBilledAt),
		ScheduledEffectiveAt: nullTimeProto(sub.ScheduledEffectiveAt),
		ScheduledResumeAt:    nullTimeProto(sub.ScheduledResumeAt),
		CancelRequestedAt:    nullTimeProto(sub.CancelRequestedAt),
		CanceledAt:           nullTimeProto(sub.CanceledAt),
		PausedAt:             nullTimeProto(sub.PausedAt),
		StartedAt:            nullTimeProto(sub.StartedAt),
		ScheduledAction:      sub.ScheduledAction.String,
		Address:              addressProto(view.Address),
	}
}

func addressProto(address *paymentmodels.PaymentAddress) *BillingAddress {
	if address == nil {
		return nil
	}
	return &BillingAddress{
		AddressId:   address.AddressID,
		CountryCode: address.CountryCode,
		FirstLine:   address.FirstLine.String,
		SecondLine:  address.SecondLine.String,
		Region:      address.Region.String,
		City:        address.City.String,
		PostalCode:  address.PostalCode.String,
		Description: address.Description.String,
		Status:      address.Status.String,
	}
}

func transactionProto(transaction paymentmodels.PaymentTransaction) *PaymentTransaction {
	return &PaymentTransaction{
		Id:               transaction.TransactionID,
		Status:           transaction.Status,
		SubscriptionId:   transaction.SubscriptionID.String,
		CustomerId:       transaction.CustomerID.String,
		AddressId:        transaction.AddressID.String,
		Origin:           transaction.Origin.String,
		InvoiceNumber:    transaction.InvoiceNumber.String,
		CurrencyCode:     transaction.CurrencyCode,
		SubtotalMinor:    transaction.SubtotalMinor,
		DiscountMinor:    transaction.DiscountMinor,
		TaxMinor:         transaction.TaxMinor,
		TotalMinor:       transaction.TotalMinor,
		BilledAt:         nullTimeProto(transaction.BilledAt),
		Environment:      transaction.Environment,
		InvoiceAvailable: paymentsvc.InvoiceAvailable(transaction),
	}
}

func paymentMethodProto(method paymentmodels.PaymentMethod) *PaymentMethod {
	return &PaymentMethod{
		Id:          method.PaymentMethodID,
		CustomerId:  method.CustomerID,
		AddressId:   method.AddressID.String,
		Type:        method.Type,
		Brand:       method.Brand.String,
		Last4:       method.Last4.String,
		ExpiryMonth: method.ExpiryMonth,
		ExpiryYear:  method.ExpiryYear,
		PaypalEmail: method.PaypalEmail.String,
		Origin:      method.Origin.String,
		SavedAt:     nullTimeProto(method.SavedAt),
		Environment: method.Environment,
	}
}
