package consumers_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers/contracts"
)

func TestPermanentWrapsAndClassifies(t *testing.T) {
	cause := errors.New("boom")
	wrapped := contracts.Permanent(cause)
	if !errors.Is(wrapped, cause) {
		t.Fatal("Permanent must wrap the cause")
	}
	if !contracts.IsPermanent(wrapped) {
		t.Fatal("IsPermanent must classify the wrapped error")
	}
	if !contracts.IsPermanent(fmt.Errorf("outer: %w", wrapped)) {
		t.Fatal("IsPermanent must see through outer wrapping")
	}
	if contracts.IsPermanent(cause) {
		t.Fatal("plain errors must not classify as permanent")
	}
	if contracts.Permanent(nil) != nil {
		t.Fatal("Permanent(nil) must stay nil")
	}
}
