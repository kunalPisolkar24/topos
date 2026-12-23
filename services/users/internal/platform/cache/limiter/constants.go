package limiter

import "time"

// limiterTimeout bounds the counter call. The check fails open, so the cost of
// a cache fault is the wait: it must be a fraction of the socket timeout
// rather than the seconds a stalled redis would otherwise hold a write.
const limiterTimeout = 250 * time.Millisecond
