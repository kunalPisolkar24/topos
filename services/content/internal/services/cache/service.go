package cache

import (
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/coalescer"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/entries"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	chatrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/chat"
)

// CachedChat is the cache-aside decorator over the chat repository: reads
// serve the negative-cache-guarded, lock-filled entries, and writes
// invalidate the entries they make stale.
type CachedChat struct {
	repo      chatrepo.Repository
	cache     entries.Cache
	locker    lock.Locker
	flights   coalescer.Coalescer
	policy    lock.Policy
	logger    *zap.Logger
	telemetry observability.Telemetry
}

var _ chatrepo.Repository = (*CachedChat)(nil)

func NewCachedChat(deps CachedChatDependencies) *CachedChat {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &CachedChat{
		repo: deps.Repo, cache: deps.Cache, locker: deps.Locker, flights: deps.Flights,
		policy: deps.Policy, logger: deps.Logger, telemetry: deps.Telemetry,
	}
}
