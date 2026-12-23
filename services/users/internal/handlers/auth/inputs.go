package auth

import "github.com/kunalPisolkar24/detectAI/services/users/internal/services"

type Dependencies struct {
	Auth  services.AuthService
	OAuth services.OAuthService
}

type UserDependencies struct {
	Users services.UserService
	Usage services.UsageService
	OAuth services.OAuthService
}
