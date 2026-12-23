package ratelimit

import (
	"errors"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/limiter"
)

var errRateLimitExceeded = errors.New("rate limit exceeded")

// Refusal is the typed budget-exhaustion error: the GraphQL presenter
// and the REST middleware both render it from the Decision it carries.
type Refusal struct {
	Scope    Scope
	Decision limiter.Decision
}

func (r *Refusal) Error() string { return errRateLimitExceeded.Error() }
func (r *Refusal) Unwrap() error { return errRateLimitExceeded }
