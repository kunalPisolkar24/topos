package utils

import (
	"errors"
	"fmt"

	driver "go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
)

func WrapNotFound(op string, err error) error {
	if errors.Is(err, driver.ErrNoDocuments) {
		return models.ErrNotFound
	}
	return Wrap(op, err)
}

func Wrap(op string, err error) error {
	if err == nil {
		return nil
	}
	if driver.IsNetworkError(err) || driver.IsTimeout(err) {
		return fmt.Errorf("repository: %s: %w: %w", op, models.ErrUnavailable, err)
	}
	return fmt.Errorf("repository: %s: %w", op, err)
}
