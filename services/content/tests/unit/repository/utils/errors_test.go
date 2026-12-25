package utils_test

import (
	"context"
	"errors"
	"testing"

	driver "go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	"github.com/kunalPisolkar24/topos/services/content/internal/repository/utils"
)

func TestWrapNilAndTimeoutErrors(t *testing.T) {
	if err := utils.Wrap("op", nil); err != nil {
		t.Errorf("Wrap(nil) = %v, want nil", err)
	}

	plain := errors.New("plain failure")
	if err := utils.Wrap("op", plain); !errors.Is(err, plain) {
		t.Errorf("Wrap(plain) = %v, want it to carry the plain failure", err)
	}

	timeout := utils.Wrap("op", context.DeadlineExceeded)
	if !errors.Is(timeout, models.ErrUnavailable) {
		t.Errorf("Wrap(deadline) = %v, want ErrUnavailable", timeout)
	}
	if !errors.Is(timeout, context.DeadlineExceeded) {
		t.Errorf("Wrap(deadline) = %v, want the deadline error preserved", timeout)
	}
}

func TestWrapNotFoundMapsOnlyNoDocuments(t *testing.T) {
	if err := utils.WrapNotFound("op", driver.ErrNoDocuments); !errors.Is(err, models.ErrNotFound) {
		t.Errorf("WrapNotFound(no documents) = %v, want ErrNotFound", err)
	}
	plain := errors.New("plain failure")
	if err := utils.WrapNotFound("op", plain); !errors.Is(err, plain) {
		t.Errorf("WrapNotFound(plain) = %v, want the wrapped plain failure", err)
	}
}
