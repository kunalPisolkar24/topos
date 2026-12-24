package ratelimit

import "errors"

var errRateLimitExceeded = errors.New("rate limit exceeded")
