package events

import "time"

// Claimable reports whether a relay may claim the event now: a PENDING
// event whose backoff has elapsed, or a CLAIMED event whose lease
// lapsed (its relay crashed or stalled). Terminal states never claim.
func (e OutboxEvent) Claimable(now time.Time) bool {
	switch e.Status {
	case OutboxStatusPending:
		return !e.NextAttemptAt.After(now)
	case OutboxStatusClaimed:
		return e.LeaseExpiresAt != nil && !e.LeaseExpiresAt.After(now)
	default:
		return false
	}
}

// MarkClaimed moves the event to CLAIMED under a lease held by by.
func (e *OutboxEvent) MarkClaimed(by string, now time.Time, lease time.Duration) {
	expiry := now.Add(lease)
	e.Status = OutboxStatusClaimed
	e.ClaimedBy = by
	e.LeaseExpiresAt = &expiry
}

// MarkPublished settles the event after the relay's publish succeeded,
// clearing the claim it published under.
func (e *OutboxEvent) MarkPublished(now time.Time) {
	publishedAt := now
	e.Status = OutboxStatusPublished
	e.PublishedAt = &publishedAt
	e.ClaimedBy = ""
	e.LeaseExpiresAt = nil
}

// MarkFailed records a failed publish: the attempt count grows, the
// claim clears, and the event either reschedules with backoff or, once
// attempts reach MaxAttempts, settles DEAD for manual replay.
func (e *OutboxEvent) MarkFailed(err error, now time.Time) {
	e.Attempts++
	if err != nil {
		e.LastError = err.Error()
	} else {
		e.LastError = "publish failed"
	}
	e.ClaimedBy = ""
	e.LeaseExpiresAt = nil
	if e.Attempts >= MaxAttempts {
		e.Status = OutboxStatusDead
		return
	}
	e.Status = OutboxStatusPending
	e.NextAttemptAt = now.Add(Backoff(e.Attempts))
}

// ResetForReplay returns a DEAD event to PENDING with a clean retry
// slate, for manual replay after the underlying fault is fixed. The
// replay count survives the reset so repeated replays stay visible.
func (e *OutboxEvent) ResetForReplay(now time.Time) {
	e.Status = OutboxStatusPending
	e.Attempts = 0
	e.ReplayCount++
	e.LastError = ""
	e.ClaimedBy = ""
	e.LeaseExpiresAt = nil
	e.PublishedAt = nil
	e.NextAttemptAt = now
}

// Backoff returns the reschedule delay after the given number of failed
// attempts: exponential from BaseBackoff, capped at MaxBackoff.
func Backoff(attempts int) time.Duration {
	if attempts < 1 {
		attempts = 1
	}
	delay := BaseBackoff
	for i := 1; i < attempts; i++ {
		delay *= 2
		if delay >= MaxBackoff {
			return MaxBackoff
		}
	}
	return delay
}
