package sessions

import (
	"time"

	"github.com/google/uuid"
)

type TouchSessionInput struct {
	ID        uuid.UUID
	SeenAt    time.Time
	ExpiresAt time.Time
	MaxAge    time.Duration
}
