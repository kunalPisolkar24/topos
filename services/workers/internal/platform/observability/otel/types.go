package otel

import "github.com/kunalPisolkar24/topos/services/workers/internal/platform/observability"

type (
	JobStatus      = observability.JobStatus
	FailureReason  = observability.FailureReason
	DownstreamCode = observability.DownstreamCode
)

type Config struct {
	Endpoint       string
	LicenseKey     string
	ServiceName    string
	ServiceVersion string
	SampleRatio    float64
	Level          string
}
