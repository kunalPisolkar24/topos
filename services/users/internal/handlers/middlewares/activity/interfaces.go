package activity

import (
	"context"

	sessionsrepo "github.com/kunalPisolkar24/topos/services/users/internal/repository/sessions"
)

type SessionToucher interface {
	TouchSession(ctx context.Context, in sessionsrepo.TouchSessionInput) (bool, error)
}
