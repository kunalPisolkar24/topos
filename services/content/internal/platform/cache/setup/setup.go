package setup

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/client"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/coalescer"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/limiter"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/store"
)

type Plane struct {
	Store   store.Store
	Locker  lock.Locker
	Limiter limiter.Limiter
	Flights coalescer.Coalescer
}

// New builds the Redis-backed plane. A malformed endpoint is a permanent
// misconfiguration and fails; connectivity does not. The ping is diagnostic
// only: when Redis is unreachable the service runs on Mongo alone and the
// same client reconnects by itself once Redis returns, while every cache
// fault is absorbed at the service layer so no RPC fails on Redis.
func New(ctx context.Context, endpoint string, pool client.PoolConfig, logger *zap.Logger) (Plane, func(context.Context) error, error) {
	if logger == nil {
		logger = zap.NewNop()
	}
	conn, err := client.New(endpoint, pool)
	if err != nil {
		return Plane{}, nil, fmt.Errorf("redis: setup: %w", err)
	}
	if err := conn.Ping(ctx); err != nil {
		logger.Warn("redis unavailable at boot; continuing on mongo only, will reconnect", zap.Error(err))
	}
	return Plane{
		Store:   store.NewRedis(conn.Raw()),
		Locker:  lock.NewRedis(conn.Raw()),
		Limiter: limiter.NewRedis(conn.Raw()),
		Flights: coalescer.NewFlightGroup(),
	}, conn.Disconnect, nil
}
