package activity

import (
	"time"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/store"
)

type Dependencies struct {
	Touch              SessionToucher
	Cache              store.Store
	Logger             *zap.Logger
	SessionTTL         time.Duration
	SessionMaxLifetime time.Duration
}
