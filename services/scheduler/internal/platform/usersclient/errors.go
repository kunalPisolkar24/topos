package usersclient

import (
	"encoding/json"
	"fmt"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability"
)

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

func errorCodeOf(raw []byte) observability.DownstreamCode {
	var payload errorPayload
	if err := json.Unmarshal(raw, &payload); err == nil && payload.Code != "" {
		return observability.DownstreamCode(payload.Code)
	}
	return observability.DownstreamError
}
