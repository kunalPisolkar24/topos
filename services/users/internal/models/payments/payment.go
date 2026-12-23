package payments

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type PaymentCustomer struct {
	Environment    string
	CustomerID     string
	UserID         uuid.UUID
	Email          sql.NullString
	Status         sql.NullString
	LastEventID    string
	LastOccurredAt time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type PaymentAddress struct {
	Environment    string
	AddressID      string
	CustomerID     string
	CountryCode    string
	FirstLine      sql.NullString
	SecondLine     sql.NullString
	Region         sql.NullString
	City           sql.NullString
	PostalCode     sql.NullString
	Description    sql.NullString
	Status         sql.NullString
	LastEventID    string
	LastOccurredAt time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type PaymentSubscription struct {
	Environment          string
	SubscriptionID       string
	UserID               uuid.UUID
	CustomerID           sql.NullString
	AddressID            sql.NullString
	Status               string
	PriceID              sql.NullString
	CurrencyCode         sql.NullString
	ScheduledAction      sql.NullString
	ScheduledEffectiveAt sql.NullTime
	ScheduledResumeAt    sql.NullTime
	CancelRequestedAt    sql.NullTime
	CurrentPeriodStart   sql.NullTime
	CurrentPeriodEnd     sql.NullTime
	NextBilledAt         sql.NullTime
	CanceledAt           sql.NullTime
	PausedAt             sql.NullTime
	StartedAt            sql.NullTime
	LastEventID          string
	LastOccurredAt       time.Time
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

type PaymentTransaction struct {
	Environment    string
	TransactionID  string
	UserID         *uuid.UUID
	SubscriptionID sql.NullString
	CustomerID     sql.NullString
	AddressID      sql.NullString
	Status         string
	Origin         sql.NullString
	InvoiceNumber  sql.NullString
	CurrencyCode   string
	SubtotalMinor  int64
	DiscountMinor  int64
	TaxMinor       int64
	TotalMinor     int64
	BilledAt       sql.NullTime
	LastEventID    string
	LastOccurredAt time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type PaymentMethod struct {
	Environment     string
	PaymentMethodID string
	CustomerID      string
	AddressID       sql.NullString
	Type            string
	Brand           sql.NullString
	Last4           sql.NullString
	ExpiryMonth     int32
	ExpiryYear      int32
	PaypalEmail     sql.NullString
	Origin          sql.NullString
	Status          string
	SavedAt         sql.NullTime
	LastEventID     string
	LastOccurredAt  time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type TransactionFilter struct {
	Environment     string
	Statuses        []string
	BilledFrom      sql.NullTime
	BilledTo        sql.NullTime
	InvoiceContains string
	Offset          int
	Limit           int
}

type PaymentEvent struct {
	EventID        string
	Environment    string
	EventType      string
	OccurredAt     time.Time
	NotificationID sql.NullString
	Source         string
	UserID         *uuid.UUID
	CustomerID     sql.NullString
	SubscriptionID sql.NullString
	TransactionID  sql.NullString
	Payload        []byte
	Status         string
	Attempts       int
	NextAttemptAt  time.Time
	ClaimedAt      sql.NullTime
	LastError      sql.NullString
	AppliedAt      sql.NullTime
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
