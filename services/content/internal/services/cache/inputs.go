package cache

import (
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/coalescer"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/entries"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	chatrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/chat"
)

type CachedChatDependencies struct {
	Repo      chatrepo.Repository
	Cache     entries.Cache
	Locker    lock.Locker
	Flights   coalescer.Coalescer
	Policy    lock.Policy
	Logger    *zap.Logger
	Telemetry observability.Telemetry
}
