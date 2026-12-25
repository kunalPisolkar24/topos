package otel

// Instrument names are frozen; a rename is a dashboard/alert migration, not an edit.
const (
	InstrumentJobs               = "scheduler_jobs_total"
	InstrumentDuration           = "scheduler_job_duration_seconds"
	InstrumentFailures           = "scheduler_job_failures_total"
	InstrumentDownstreamRequests = "scheduler_downstream_requests_total"
	InstrumentDownstreamDuration = "scheduler_downstream_duration_seconds"
)

// New Relic's OTLP shaping: the ingest license key rides the api-key header,
// never a user key.
const (
	tracesSignal  = "/v1/traces"
	metricsSignal = "/v1/metrics"
	logsSignal    = "/v1/logs"
)

const NewRelicKeyHeader = "api-key"
