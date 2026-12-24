package lock

import "time"

func NewPolicy(ttl time.Duration) Policy {
	return Policy{
		TTL:         ttl,
		MaxAttempts: 10,
		BaseDelay:   20 * time.Millisecond,
		MaxDelay:    250 * time.Millisecond,
	}
}
