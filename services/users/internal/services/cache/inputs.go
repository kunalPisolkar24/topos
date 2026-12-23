package cache

import (
	"time"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/coalescer"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/store"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	authrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/auth"
	sessionsrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/sessions"
	usersrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/users"
)

type CachedUsersDependencies struct {
	Repo         usersrepo.UserRepository
	Store        store.Store
	Locker       lock.Locker
	Policy       lock.Policy
	QueryTimeout time.Duration
	Flights      coalescer.Coalescer
	Telemetry    observability.Telemetry
	Logger       *zap.Logger
}

type CachedSessionsDependencies struct {
	Repo         sessionsrepo.SessionRepository
	Store        store.Store
	Locker       lock.Locker
	Policy       lock.Policy
	QueryTimeout time.Duration
	Flights      coalescer.Coalescer
	Telemetry    observability.Telemetry
	Logger       *zap.Logger
}

type CachedRegistrationsDependencies struct {
	Repo         authrepo.RegistrationRepository
	Store        store.Store
	QueryTimeout time.Duration
	Logger       *zap.Logger
}
