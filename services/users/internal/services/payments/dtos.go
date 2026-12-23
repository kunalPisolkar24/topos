package payments

import "time"

type paddleEvent struct {
	EventID              string
	EventType            string
	OccurredAt           string
	Status               string
	CustomerID           string
	SubscriptionID       string
	TransactionID        string
	AddressID            string
	PriceID              string
	Email                string
	CurrencyCode         string
	Origin               string
	InvoiceNumber        string
	SubtotalMinor        int64
	DiscountMinor        int64
	TaxMinor             int64
	TotalMinor           int64
	CurrentPeriodStart   time.Time
	CurrentPeriodEnd     time.Time
	NextBilledAt         time.Time
	ScheduledAction      string
	ScheduledEffectiveAt time.Time
	ScheduledResumeAt    time.Time
	CanceledAt           time.Time
	PausedAt             time.Time
	StartedAt            time.Time
	BilledAt             time.Time
	UserID               string
	CountryCode          string
	FirstLine            string
	SecondLine           string
	Region               string
	City                 string
	PostalCode           string
	Description          string
	AddressStatus        string
	PaymentMethodID      string
	PaymentMethodType    string
	PaymentMethodOrigin  string
	SavedAt              time.Time
	CardBrand            string
	CardLast4            string
	CardExpiryMonth      int32
	CardExpiryYear       int32
	PaypalEmail          string
	Payments             []paddlePayment
}

type paddlePayment struct {
	PaymentMethodID string
	Status          string
	Type            string
	CardBrand       string
	CardLast4       string
	CardExpiryMonth int32
	CardExpiryYear  int32
	PaypalEmail     string
	CreatedAt       time.Time
}

type paddleItem struct {
	Price struct {
		ID string `json:"id"`
	} `json:"price"`
}

type paddlePayload struct {
	EventID    string `json:"event_id"`
	EventType  string `json:"event_type"`
	OccurredAt string `json:"occurred_at"`

	Data struct {
		ID             string `json:"id"`
		SubscriptionID string `json:"subscription_id"`
		TransactionID  string `json:"transaction_id"`
		CustomerID     string `json:"customer_id"`
		AddressID      string `json:"address_id"`
		Status         string `json:"status"`
		Email          string `json:"email"`
		CurrencyCode   string `json:"currency_code"`
		Origin         string `json:"origin"`
		InvoiceNumber  string `json:"invoice_number"`
		Details        struct {
			Totals struct {
				Subtotal string `json:"subtotal"`
				Discount string `json:"discount"`
				Tax      string `json:"tax"`
				Total    string `json:"total"`
			} `json:"totals"`
		} `json:"details"`
		UserID               string       `json:"userId"`
		PaddleSubscriptionID string       `json:"paddleSubscriptionId"`
		Items                []paddleItem `json:"items"`
		CurrentBillingPeriod struct {
			StartsAt string `json:"starts_at"`
			EndsAt   string `json:"ends_at"`
		} `json:"current_billing_period"`
		ScheduledChange struct {
			Action      string `json:"action"`
			EffectiveAt string `json:"effective_at"`
			ResumeAt    string `json:"resume_at"`
		} `json:"scheduled_change"`
		CustomData struct {
			UserID    string `json:"user_id"`
			UserIDAlt string `json:"userId"`
		} `json:"custom_data"`
		NextBilledAt string `json:"next_billed_at"`
		CanceledAt   string `json:"canceled_at"`
		PausedAt     string `json:"paused_at"`
		StartedAt    string `json:"started_at"`
		BilledAt     string `json:"billed_at"`
		CountryCode  string `json:"country_code"`
		FirstLine    string `json:"first_line"`
		SecondLine   string `json:"second_line"`
		Region       string `json:"region"`
		City         string `json:"city"`
		PostalCode   string `json:"postal_code"`
		Description  string `json:"description"`
		Type         string `json:"type"`
		SavedAt      string `json:"saved_at"`
		Card         *struct {
			Type        string `json:"type"`
			Last4       string `json:"last4"`
			ExpiryMonth int32  `json:"expiry_month"`
			ExpiryYear  int32  `json:"expiry_year"`
		} `json:"card"`
		Paypal *struct {
			Email string `json:"email"`
		} `json:"paypal"`
		Payments []struct {
			PaymentMethodID string `json:"payment_method_id"`
			Status          string `json:"status"`
			CreatedAt       string `json:"created_at"`
			MethodDetails   struct {
				Type string `json:"type"`
				Card *struct {
					Type        string `json:"type"`
					Last4       string `json:"last4"`
					ExpiryMonth int32  `json:"expiry_month"`
					ExpiryYear  int32  `json:"expiry_year"`
				} `json:"card"`
				Paypal *struct {
					Email      string `json:"email"`
					PayerEmail string `json:"payer_email"`
				} `json:"paypal"`
			} `json:"method_details"`
		} `json:"payments"`
	} `json:"data"`
}
