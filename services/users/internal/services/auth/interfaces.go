package auth

import (
	"context"

	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
)

type OAuthVerifier interface {
	Verify(ctx context.Context, provider authmodels.Provider, credential string) (authmodels.OAuthProfile, error)
}
