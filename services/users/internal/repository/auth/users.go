package auth

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/db/sqlc"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/repository/pgutil"
)

func (r *AuthStore) GetUserByID(ctx context.Context, id uuid.UUID) (authmodels.User, error) {
	row, err := r.queries.GetUserByID(ctx, id)
	if err != nil {
		return authmodels.User{}, pgutil.Wrap("get user by id", err, models.ErrNotFound, nil)
	}
	return userFrom(
		row.ID, row.Email, row.Name, row.FirstName, row.LastName, row.Image,
		row.EmailVerifiedAt, row.CreatedAt, row.UpdatedAt,
	), nil
}

func (r *AuthStore) GetUserByEmail(ctx context.Context, email string) (authmodels.User, error) {
	row, err := r.queries.GetUserByEmail(ctx, email)
	if err != nil {
		return authmodels.User{}, pgutil.Wrap("get user by email", err, models.ErrNotFound, nil)
	}
	return userFrom(
		row.ID, row.Email, row.Name, row.FirstName, row.LastName, row.Image,
		row.EmailVerifiedAt, row.CreatedAt, row.UpdatedAt,
	), nil
}

func (r *AuthStore) GetCredentialsByEmail(ctx context.Context, email string) (authmodels.Credentials, error) {
	row, err := r.queries.GetCredentialsByEmail(ctx, email)
	if err != nil {
		return authmodels.Credentials{}, pgutil.Wrap("get credentials by email", err, models.ErrNotFound, nil)
	}
	return authmodels.Credentials{
		UserID:       row.UserID,
		PasswordHash: row.PasswordHash,
	}, nil
}

func (r *AuthStore) UpdateUserProfile(ctx context.Context, id uuid.UUID, name, firstName, lastName, image string) error {
	err := r.queries.UpdateUserProfile(ctx, sqlc.UpdateUserProfileParams{
		ID:        id,
		Name:      name,
		FirstName: firstName,
		LastName:  lastName,
		Image:     image,
	})
	return pgutil.Wrap("update user profile", err, nil, nil)
}

func (r *AuthStore) SetEmailVerified(ctx context.Context, id uuid.UUID, verifiedAt time.Time) error {
	err := r.queries.SetEmailVerified(ctx, sqlc.SetEmailVerifiedParams{
		ID:         id,
		VerifiedAt: pgutil.Timestamp(verifiedAt),
	})
	return pgutil.Wrap("set email verified", err, nil, nil)
}

func userFrom(
	id uuid.UUID,
	email, name, firstName, lastName, image string,
	verifiedAt pgtype.Timestamptz,
	createdAt, updatedAt pgtype.Timestamptz,
) authmodels.User {
	return authmodels.User{
		ID:              id,
		Email:           email,
		Name:            pgutil.NullString(name),
		FirstName:       pgutil.NullString(firstName),
		LastName:        pgutil.NullString(lastName),
		Image:           pgutil.NullString(image),
		EmailVerifiedAt: pgutil.NullTime(verifiedAt),
		PasswordHash:    sql.NullString{},
		CreatedAt:       createdAt.Time,
		UpdatedAt:       updatedAt.Time,
	}
}
