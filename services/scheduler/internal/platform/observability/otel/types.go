package otel

import "github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability"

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
	Environment    string
	SampleRatio    float64
	Level          string
}
