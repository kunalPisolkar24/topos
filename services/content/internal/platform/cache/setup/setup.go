package setup

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/cache/client"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/cache/entries"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/cache/limiter"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/cache/store"
)

type Plane struct {
	Entries entries.Cache
	Limiter limiter.Limiter
	Locker  lock.Locker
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
		Entries: entries.New(store.NewRedis(conn)),
		Limiter: limiter.NewRedis(conn),
		Locker:  lock.NewRedis(conn),
	}, conn.Disconnect, nil
}
