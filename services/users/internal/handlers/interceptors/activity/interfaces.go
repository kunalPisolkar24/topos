package activity

import (
	"context"

	authrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/auth"
)

type SessionToucher interface {
	TouchSession(ctx context.Context, in authrepo.TouchSessionInput) (bool, error)
}
