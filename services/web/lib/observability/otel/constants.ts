// Instrument names are frozen; a rename is a dashboard/alert migration, not an edit.
export const INSTRUMENT_USERS_CALLS = "users_service_calls_total"
export const INSTRUMENT_USERS_DURATION = "users_service_call_duration_seconds"
export const INSTRUMENT_DOCUMENT_PARSER_CALLS = "document_parser_calls_total"
export const INSTRUMENT_DOCUMENT_PARSER_DURATION = "document_parser_duration_seconds"
export const INSTRUMENT_AUTH_FAILURES = "auth_failures_total"
export const INSTRUMENT_ANALYSIS_DURATION = "analysis_duration_seconds"

// New Relic's OTLP shaping: the ingest license key rides the api-key header,
// never a user key.
export const TRACES_PATH = "/v1/traces"
export const METRICS_PATH = "/v1/metrics"
export const LOGS_PATH = "/v1/logs"

export const NEW_RELIC_KEY_HEADER = "api-key"

export const ATTR_PROCEDURE = "procedure"
export const ATTR_STATUS = "status"
export const ATTR_REASON = "reason"
export const ATTR_MODEL = "model"
export const ATTR_TARGET = "target"
