package otel

const (
	InstrumentJobs               = "scheduler_jobs_total"
	InstrumentDuration           = "scheduler_job_duration_seconds"
	InstrumentFailures           = "scheduler_job_failures_total"
	InstrumentDownstreamRequests = "scheduler_downstream_requests_total"
	InstrumentDownstreamDuration = "scheduler_downstream_duration_seconds"
)

const (
	defaultServiceName    = "scheduler"
	defaultServiceVersion = "dev"
	defaultEnvironment    = "dev"
	defaultSampleRatio    = 1.0
)

const (
	tracesSignal  = "/v1/traces"
	metricsSignal = "/v1/metrics"
	logsSignal    = "/v1/logs"
)

const NewRelicKeyHeader = "api-key"
