package contentclient

import "github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability"

type Dependencies struct {
	BaseURL   string
	APIKey    string
	Telemetry observability.Telemetry
}
