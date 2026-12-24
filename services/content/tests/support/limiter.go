package testsupport

import (
	"context"

	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/cache/limiter"
)

type AllowAllLimiter struct{}

var _ limiter.Limiter = AllowAllLimiter{}

func (AllowAllLimiter) Consume(_ context.Context, _, _ string, limit int) (limiter.Decision, error) {
	return limiter.Decision{Allowed: true}, nil
}
