package services

import (
	"time"

	"github.com/google/uuid"

	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
	paymentmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/payments"
)

type AuthSession struct {
	SessionID uuid.UUID
	User      authmodels.User
}

type PaymentBatchResult struct {
	Applied  int
	Stale    int
	Ignored  int
	Retried  int
	Orphaned int
}

type SubscriptionView struct {
	Subscription *paymentmodels.PaymentSubscription
	Address      *paymentmodels.PaymentAddress
}

type UsageView struct {
	DailyCount int
	TotalCount int64
	Remaining  int
	DailyLimit int
	Premium    bool
}

type EffectiveFrom int

const (
	EffectiveFromNextBillingPeriod EffectiveFrom = iota
	EffectiveFromImmediately
)

type OnResume int

const (
	OnResumeStartNewBillingPeriod OnResume = iota
	OnResumeContinueExistingBillingPeriod
)

type PauseOptions struct {
	EffectiveFrom EffectiveFrom
	ResumeAt      time.Time
	OnResume      OnResume
}

type ResumeOptions struct {
	Immediate bool
	At        time.Time
	OnResume  OnResume
}
