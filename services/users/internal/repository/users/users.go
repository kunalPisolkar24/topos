package users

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

func (r *UserStore) GetUserByID(ctx context.Context, id uuid.UUID) (authmodels.User, error) {
	row, err := r.queries.GetUserByID(ctx, id)
	if err != nil {
		return authmodels.User{}, pgutil.Wrap("get user by id", err, models.ErrNotFound, nil)
	}
	return userFrom(
		row.ID, row.Email, row.Username, row.Name, row.FirstName, row.LastName,
		row.AvatarUrl, row.Bio, row.BannerUrl,
		row.EmailVerifiedAt, row.CreatedAt, row.UpdatedAt,
	), nil
}

func (r *UserStore) GetUserByEmail(ctx context.Context, email string) (authmodels.User, error) {
	row, err := r.queries.GetUserByEmail(ctx, email)
	if err != nil {
		return authmodels.User{}, pgutil.Wrap("get user by email", err, models.ErrNotFound, nil)
	}
	return userFrom(
		row.ID, row.Email, row.Username, row.Name, row.FirstName, row.LastName,
		row.AvatarUrl, row.Bio, row.BannerUrl,
		row.EmailVerifiedAt, row.CreatedAt, row.UpdatedAt,
	), nil
}

func (r *UserStore) GetUserByUsername(ctx context.Context, username string) (authmodels.User, error) {
	row, err := r.queries.GetUserByUsername(ctx, username)
	if err != nil {
		return authmodels.User{}, pgutil.Wrap("get user by username", err, models.ErrNotFound, nil)
	}
	return userFrom(
		row.ID, row.Email, row.Username, row.Name, row.FirstName, row.LastName,
		row.AvatarUrl, row.Bio, row.BannerUrl,
		row.EmailVerifiedAt, row.CreatedAt, row.UpdatedAt,
	), nil
}

func (r *UserStore) GetCredentialsByEmail(ctx context.Context, email string) (authmodels.Credentials, error) {
	row, err := r.queries.GetCredentialsByEmail(ctx, email)
	if err != nil {
		return authmodels.Credentials{}, pgutil.Wrap("get credentials by email", err, models.ErrNotFound, nil)
	}
	return authmodels.Credentials{
		UserID:       row.UserID,
		PasswordHash: row.PasswordHash,
	}, nil
}

func (r *UserStore) UpdateUserProfile(ctx context.Context, in UpdateUserProfileInput) error {
	err := r.queries.UpdateUserProfile(ctx, sqlc.UpdateUserProfileParams{
		ID:        in.ID,
		Username:  in.Username,
		Name:      in.Name,
		FirstName: in.FirstName,
		LastName:  in.LastName,
		AvatarUrl: in.AvatarURL,
		Bio:       in.Bio,
		BannerUrl: in.BannerURL,
	})
	return pgutil.Wrap("update user profile", err, nil, models.ErrUsernameTaken)
}

func (r *UserStore) SetEmailVerified(ctx context.Context, id uuid.UUID, verifiedAt time.Time) error {
	err := r.queries.SetEmailVerified(ctx, sqlc.SetEmailVerifiedParams{
		ID:         id,
		VerifiedAt: pgutil.Timestamp(verifiedAt),
	})
	return pgutil.Wrap("set email verified", err, nil, nil)
}

func userFrom(
	id uuid.UUID,
	email, username, name, firstName, lastName, avatarURL, bio, bannerURL string,
	verifiedAt pgtype.Timestamptz,
	createdAt, updatedAt pgtype.Timestamptz,
) authmodels.User {
	return authmodels.User{
		ID:              id,
		Email:           email,
		Username:        username,
		Name:            pgutil.NullString(name),
		FirstName:       pgutil.NullString(firstName),
		LastName:        pgutil.NullString(lastName),
		AvatarURL:       pgutil.NullString(avatarURL),
		Bio:             pgutil.NullString(bio),
		BannerURL:       pgutil.NullString(bannerURL),
		EmailVerifiedAt: pgutil.NullTime(verifiedAt),
		PasswordHash:    sql.NullString{},
		CreatedAt:       createdAt.Time,
		UpdatedAt:       updatedAt.Time,
	}
}
