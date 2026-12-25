package util

import (
	"math/rand/v2"
	"time"
)

func SpreadTTL(ttl time.Duration, percent int) time.Duration {
	if ttl <= 0 {
		return ttl
	}
	spread := int64(ttl) * int64(percent) / 100
	if spread <= 0 {
		return ttl
	}
	return ttl + time.Duration(rand.Int64N(spread+1))
}

func JitterDown(delay, limit time.Duration) time.Duration {
	if limit <= 0 {
		limit = delay
	}
	if delay <= 0 {
		return 0
	}
	bound := min(delay, limit)
	return time.Duration(rand.Int64N(int64(bound)))
}
