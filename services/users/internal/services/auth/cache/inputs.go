package cache

import (
	"time"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/coalescer"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/store"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	authrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/auth"
)

type CachedUsersDependencies struct {
	Repo         authrepo.UserRepository
	Store        store.Store
	Locker       lock.Locker
	Policy       lock.Policy
	QueryTimeout time.Duration
	Flights      coalescer.Coalescer
	Telemetry    observability.Telemetry
	Logger       *zap.Logger
}

type CachedSessionsDependencies struct {
	Repo         authrepo.SessionRepository
	Store        store.Store
	Locker       lock.Locker
	Policy       lock.Policy
	QueryTimeout time.Duration
	Flights      coalescer.Coalescer
	Telemetry    observability.Telemetry
	Logger       *zap.Logger
}
