package setup

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/client"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/coalescer"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/limiter"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/store"
)

type Plane struct {
	Store   store.Store
	Locker  lock.Locker
	Limiter limiter.Limiter
	Flights coalescer.Coalescer
}

// New builds the Redis-backed plane. A malformed endpoint is a permanent
// misconfiguration and fails; connectivity does not. The ping is diagnostic
// only: when Redis is unreachable the service runs on Postgres alone and
// the same client reconnects by itself once Redis returns.
func New(ctx context.Context, endpoint string, pool client.PoolConfig, logger *zap.Logger) (Plane, func(context.Context) error, error) {
	if logger == nil {
		logger = zap.NewNop()
	}
	conn, err := client.New(endpoint, pool)
	if err != nil {
		return Plane{}, nil, fmt.Errorf("redis: setup: %w", err)
	}
	if err := conn.Ping(ctx); err != nil {
		logger.Warn("redis unavailable at boot; continuing on postgres only, will reconnect", zap.Error(err))
	}
	return Plane{
		Store:   store.NewRedis(conn.Raw()),
		Locker:  lock.NewRedis(conn.Raw()),
		Limiter: limiter.NewRedis(conn.Raw()),
		Flights: coalescer.NewFlightGroup(),
	}, conn.Disconnect, nil
}
