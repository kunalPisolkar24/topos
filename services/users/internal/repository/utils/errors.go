package utils

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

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
