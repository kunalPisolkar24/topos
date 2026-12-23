// Package util holds helpers shared by more than one cache subpackage.
// Helpers with a single caller stay local to their owning subpackage.
package util

import (
	"math/rand/v2"
	"time"
)

// SpreadTTL returns ttl plus a uniform random spread of up to percent of
// ttl, so entries written together do not expire together. A
// non-positive ttl (no expiry) or a spread too small to express passes
// through unchanged.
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

// JitterDown returns a uniform random duration in [0, min(delay, limit)],
// for retry backoff sleeps. A non-positive limit falls back to delay; a
// non-positive delay waits nothing.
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
