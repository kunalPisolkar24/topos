package clients

import (
	"net/http"

	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/observability"
)

type Dependencies struct {
	BaseURL   string
	APIKey    string
	HTTP      *http.Client
	Telemetry observability.Telemetry
}

type Request struct {
	Method    string
	Procedure string
	Path      string
	Body      any
	Headers   map[string]string
}
