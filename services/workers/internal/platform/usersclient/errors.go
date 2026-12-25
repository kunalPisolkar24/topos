package usersclient

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/observability"
)

// ErrInvalidArgument marks a users rejection of the request itself: the
// same request will be rejected on every retry.
var ErrInvalidArgument = errors.New("users: invalid argument")

// Error is a non-2xx users response carrying its Connect code.
type Error struct {
	Path       string
	Status     string
	StatusCode int
	Code       observability.DownstreamCode
	Detail     string
}

func (e *Error) Error() string {
	return fmt.Sprintf("users: %s returned %s [%s]: %s", e.Path, e.Status, e.Code, e.Detail)
}

func (e *Error) Is(target error) bool {
	return target == ErrInvalidArgument && e.Code == codeInvalidArgument
}

func errorCodeOf(raw []byte) observability.DownstreamCode {
	var payload struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(raw, &payload); err == nil && payload.Code != "" {
		return observability.DownstreamCode(payload.Code)
	}
	return observability.DownstreamError
}
