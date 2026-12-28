package clients

import (
	"fmt"

	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/observability"
)

type Error struct {
	Service    string
	Procedure  string
	Path       string
	Status     string
	StatusCode int
	Code       observability.DownstreamCode
	Detail     string
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s: %s returned %s [%s]: %s", e.Service, e.Path, e.Status, e.Code, e.Detail)
}
