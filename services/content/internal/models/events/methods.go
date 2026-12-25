package events

import "time"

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

func (e *OutboxEvent) MarkClaimed(by string, now time.Time, lease time.Duration) {
	expiry := now.Add(lease)
	e.Status = OutboxStatusClaimed
	e.ClaimedBy = by
	e.LeaseExpiresAt = &expiry
}

func (e *OutboxEvent) MarkPublished(now time.Time) {
	publishedAt := now
	e.Status = OutboxStatusPublished
	e.PublishedAt = &publishedAt
	e.ClaimedBy = ""
	e.LeaseExpiresAt = nil
}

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
