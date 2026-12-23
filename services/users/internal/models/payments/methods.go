package payments

import "time"

// Entitled reports whether the subscription grants premium access in
// environment at now: an active or trialing subscription in that
// environment whose billing period has not ended and whose scheduled
// cancel or pause has not taken effect. A missing current period end is
// not entitled: premium must never rest on an unbounded row.
func (s PaymentSubscription) Entitled(environment string, now time.Time) bool {
	if environment != "" && s.Environment != environment {
		return false
	}
	if s.Status != SubscriptionStatusActive && s.Status != SubscriptionStatusTrialing {
		return false
	}
	if s.ScheduledAction.Valid && s.ScheduledEffectiveAt.Valid &&
		(s.ScheduledAction.String == ScheduledActionCancel || s.ScheduledAction.String == ScheduledActionPause) &&
		!s.ScheduledEffectiveAt.Time.After(now) {
		return false
	}
	if !s.CurrentPeriodEnd.Valid || !s.CurrentPeriodEnd.Time.After(now) {
		return false
	}
	return true
}
