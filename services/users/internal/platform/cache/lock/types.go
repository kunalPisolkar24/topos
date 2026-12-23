package lock

import "time"

type Policy struct {
	TTL         time.Duration
	MaxAttempts int
	BaseDelay   time.Duration
	MaxDelay    time.Duration
}

func NewPolicy(ttl time.Duration) Policy {
	return Policy{
		TTL:         ttl,
		MaxAttempts: 10,
		BaseDelay:   20 * time.Millisecond,
		MaxDelay:    250 * time.Millisecond,
	}
}
