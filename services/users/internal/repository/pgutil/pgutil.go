// Package pgutil holds the sqlc/pgx conversions shared by the repository stores.
package pgutil

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
)

func Wrap(op string, err error, notFound, conflict error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) && notFound != nil {
		return fmt.Errorf("repository: %s: %w: %w", op, notFound, err)
	}
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pgErr.Code {
		case "23505":
			if pgErr.ConstraintName == "users_username_key" {
				return fmt.Errorf("repository: %s: %w: %w", op, models.ErrUsernameTaken, err)
			}
			if conflict != nil {
				return fmt.Errorf("repository: %s: %w: %w", op, conflict, err)
			}
		case "23514":
			return fmt.Errorf("repository: %s: %w: %w", op, models.ErrInvalidArgument, err)
		case "23503":
			if notFound != nil {
				return fmt.Errorf("repository: %s: %w: %w", op, notFound, err)
			}
		}
	}
	if pgconn.Timeout(err) || pgconn.SafeToRetry(err) || errors.Is(err, context.Canceled) {
		return fmt.Errorf("repository: %s: %w: %w", op, models.ErrUnavailable, err)
	}
	return fmt.Errorf("repository: %s: %w", op, err)
}

func NullString(value string) sql.NullString {
	if value == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: value, Valid: true}
}

func Text(value sql.NullString) string {
	if !value.Valid {
		return ""
	}
	return value.String
}

func NullTime(value pgtype.Timestamptz) sql.NullTime {
	if !value.Valid {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: value.Time, Valid: true}
}

func Timestamp(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value, Valid: true}
}

func Date(value time.Time) pgtype.Date {
	return pgtype.Date{Time: value, Valid: true}
}

func NullableTimestamp(value sql.NullTime) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value.Time, Valid: value.Valid}
}

func NullableUUID(value uuid.UUID) *uuid.UUID {
	if value == uuid.Nil {
		return nil
	}
	return &value
}

func UUIDValue(value *uuid.UUID) uuid.UUID {
	if value == nil {
		return uuid.Nil
	}
	return *value
}

func Interval(value time.Duration) pgtype.Interval {
	return pgtype.Interval{Microseconds: value.Microseconds(), Valid: true}
}
