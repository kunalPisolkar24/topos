package decorator

import (
	"time"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/coalescer"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/store"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
)

type Config struct {
	Store        store.Store
	Locker       lock.Locker
	Policy       lock.Policy
	Flights      coalescer.Coalescer
	QueryTimeout time.Duration
	Telemetry    observability.Telemetry
	Logger       *zap.Logger
}

type Operations struct {
	Get               string
	Pointer           string
	Epoch             string
	Negative          string
	Put               string
	Invalidate        string
	InvalidateWarning string
}
