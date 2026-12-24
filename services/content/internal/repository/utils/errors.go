// Package utils holds the driver-error translation and conversion helpers
// shared by the repository stores.
package utils

import (
	"errors"
	"fmt"

	driver "go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
)

// WrapNotFound is Wrap for single-document operations: the driver reports a
// missing document plainly, and callers answer models.ErrNotFound for it.
func WrapNotFound(op string, err error) error {
	if errors.Is(err, driver.ErrNoDocuments) {
		return models.ErrNotFound
	}
	return Wrap(op, err)
}

// Wrap classifies a driver fault: an unreachable source is the shared
// sentinel, so the transport layer can map it without the driver.
func Wrap(op string, err error) error {
	if err == nil {
		return nil
	}
	if driver.IsNetworkError(err) || driver.IsTimeout(err) {
		return fmt.Errorf("repository: %s: %w: %w", op, models.ErrUnavailable, err)
	}
	return fmt.Errorf("repository: %s: %w", op, err)
}
