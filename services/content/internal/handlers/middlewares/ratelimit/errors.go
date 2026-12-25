package ratelimit

import (
	"errors"

	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/limiter"
)

var errRateLimitExceeded = errors.New("rate limit exceeded")

type Refusal struct {
	Scope    Scope
	Decision limiter.Decision
}

func (r *Refusal) Error() string { return errRateLimitExceeded.Error() }
func (r *Refusal) Unwrap() error { return errRateLimitExceeded }
