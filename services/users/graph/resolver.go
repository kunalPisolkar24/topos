package graph

import (
	authsvc "github.com/kunalPisolkar24/detectAI/services/users/internal/services/auth"
	sessionsvc "github.com/kunalPisolkar24/detectAI/services/users/internal/services/sessions"
	usersvc "github.com/kunalPisolkar24/detectAI/services/users/internal/services/users"
)

// Resolver is the dependency bundle behind every GraphQL resolver. The
// services are the transport-neutral use-case layer; nothing here knows
// about HTTP or protobuf.
type Resolver struct {
	Auth           authsvc.AuthService
	Users          usersvc.UserService
	SessionService sessionsvc.SessionService
	OAuth          authsvc.OAuthService
}

func NewResolver(auth authsvc.AuthService, users usersvc.UserService, sessions sessionsvc.SessionService, oauth authsvc.OAuthService) *Resolver {
	return &Resolver{Auth: auth, Users: users, SessionService: sessions, OAuth: oauth}
}
