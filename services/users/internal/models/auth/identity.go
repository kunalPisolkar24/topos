package auth

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type Provider string

type Identity struct {
	ID                uuid.UUID
	UserID            uuid.UUID
	Provider          Provider
	ProviderAccountID string
	ProviderEmail     sql.NullString
	PasswordHash      sql.NullString
	CreatedAt         time.Time
	UpdatedAt         time.Time
}
