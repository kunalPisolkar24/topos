package otel

import "github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"

type (
	RPCStatus       = observability.RPCStatus
	CacheResult     = observability.CacheResult
	DatastoreResult = observability.DatastoreResult
)

type Config struct {
	Endpoint       string
	LicenseKey     string
	ServiceName    string
	ServiceVersion string
	Environment    string
	SampleRatio    float64
	Level          string
}
