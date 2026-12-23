// Package decorator holds the cache-aside engine shared by the service
// cache decorators: negative caching, lock-guarded read-through, and
// telemetry-wrapped store access. Domain decorators supply repositories,
// keys, payloads, and operation names; the mechanics live here.
package decorator

import (
	"time"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/coalescer"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/store"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
)

// Config carries the platform cache plane plus the per-query budget every
// decorator shares. One Config is assembled at boot and passed to all
// decorators.
type Config struct {
	Store        store.Store
	Locker       lock.Locker
	Policy       lock.Policy
	Flights      coalescer.Coalescer
	QueryTimeout time.Duration
	Telemetry    observability.Telemetry
	Logger       *zap.Logger
}

// Operations names the telemetry operations of one decorator domain. An
// empty operation disables recording for that path (CachedAuth records no
// invalidation metric today and keeps it that way).
type Operations struct {
	Get               string
	Pointer           string
	Epoch             string
	Negative          string
	Put               string
	Invalidate        string
	InvalidateWarning string
}
