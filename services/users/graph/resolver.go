package graph

import (
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
)

// Resolver is the dependency bundle behind every GraphQL resolver. The
// services are the transport-neutral use-case layer; nothing here knows
// about HTTP or protobuf.
type Resolver struct {
	Auth  services.AuthService
	Users services.UserService
	OAuth services.OAuthService
}

func NewResolver(auth services.AuthService, users services.UserService, oauth services.OAuthService) *Resolver {
	return &Resolver{Auth: auth, Users: users, OAuth: oauth}
}
