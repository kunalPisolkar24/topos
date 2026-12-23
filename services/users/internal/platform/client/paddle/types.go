package paddle

import "time"

type InvoiceURL struct {
	URL       string
	ExpiresAt time.Time
}

type ScheduledChange struct {
	Action      string
	EffectiveAt time.Time
	ResumeAt    time.Time
}

type Subscription struct {
	ID                 string
	Status             string
	ScheduledChange    *ScheduledChange
	CurrentPeriodStart time.Time
	CurrentPeriodEnd   time.Time
	NextBilledAt       time.Time
	CanceledAt         time.Time
	PausedAt           time.Time
}

type Address struct {
	ID          string
	CustomerID  string
	Description string
	FirstLine   string
	SecondLine  string
	City        string
	PostalCode  string
	Region      string
	CountryCode string
	Status      string
	UpdatedAt   time.Time
}

type AddressUpdate struct {
	FirstLine   string
	SecondLine  string
	City        string
	PostalCode  string
	Region      string
	CountryCode string
}

type PaymentMethod struct {
	ID          string
	CustomerID  string
	AddressID   string
	Type        string
	Brand       string
	Last4       string
	ExpiryMonth int32
	ExpiryYear  int32
	PaypalEmail string
}
