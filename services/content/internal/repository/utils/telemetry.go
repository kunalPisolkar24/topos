package utils

import (
	"errors"
	"time"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
)

// DatastoreResult maps a repository outcome onto its telemetry label.
func DatastoreResult(err error) observability.DatastoreResult {
	switch {
	case err == nil:
		return observability.DatastoreOK
	case errors.Is(err, models.ErrNotFound):
		return observability.DatastoreNotFound
	case errors.Is(err, models.ErrConflict):
		return observability.DatastoreConflict
	case errors.Is(err, models.ErrInvalidCursor):
		return observability.DatastoreInvalidCursor
	case errors.Is(err, models.ErrUnavailable):
		return observability.DatastoreUnavailable
	default:
		return observability.DatastoreError
	}
}

// Recorded runs fn and records the datastore operation's outcome and
// duration against telemetry.
func Recorded[T any](telemetry observability.Telemetry, operation string, fn func() (T, error)) (T, error) {
	start := time.Now()
	value, err := fn()
	telemetry.RecordDatastoreOp(operation, DatastoreResult(err), time.Since(start))
	return value, err
}

// RecordedPair is Recorded for operations returning a second value
// alongside the result and error.
func RecordedPair[T any, U any](telemetry observability.Telemetry, operation string, fn func() (T, U, error)) (T, U, error) {
	start := time.Now()
	first, second, err := fn()
	telemetry.RecordDatastoreOp(operation, DatastoreResult(err), time.Since(start))
	return first, second, err
}
