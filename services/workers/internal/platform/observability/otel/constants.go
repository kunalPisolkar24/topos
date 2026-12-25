package otel

// Instrument names are frozen; a rename is a dashboard/alert migration, not an edit.
const (
	InstrumentJobs               = "workers_jobs_total"
	InstrumentDuration           = "workers_job_duration_seconds"
	InstrumentFailures           = "workers_job_failures_total"
	InstrumentDownstreamRequests = "workers_downstream_requests_total"
	InstrumentDownstreamDuration = "workers_downstream_duration_seconds"
)

// New Relic's OTLP shaping: the ingest license key rides the api-key header,
// never a user key.
const (
	tracesSignal  = "/v1/traces"
	metricsSignal = "/v1/metrics"
	logsSignal    = "/v1/logs"
)

const NewRelicKeyHeader = "api-key"
