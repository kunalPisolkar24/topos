package cache

import (
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/decorator"
	authrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/auth"
	sessionsrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/sessions"
	usersrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/users"
)

type CachedUsersDependencies struct {
	Repo   usersrepo.UserRepository
	Config decorator.Config
}

type CachedSessionsDependencies struct {
	Repo   sessionsrepo.SessionRepository
	Config decorator.Config
}

type CachedAuthDependencies struct {
	Repo   authrepo.RegistrationRepository
	Config decorator.Config
}
