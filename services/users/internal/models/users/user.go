package users

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type Credentials struct {
	UserID       uuid.UUID
	PasswordHash string
}

type User struct {
	ID              uuid.UUID
	Email           string
	Username        string
	Name            sql.NullString
	FirstName       sql.NullString
	LastName        sql.NullString
	AvatarURL       sql.NullString
	Bio             sql.NullString
	BannerURL       sql.NullString
	EmailVerifiedAt sql.NullTime
	PasswordHash    sql.NullString
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
