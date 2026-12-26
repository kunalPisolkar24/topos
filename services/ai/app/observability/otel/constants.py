"""Frozen instrument names and attribute keys; dashboards query them by name."""

INSTRUMENT_REJECTIONS = "rejected_uploads_total"
INSTRUMENT_PARSED = "parsed_documents_total"
INSTRUMENT_FAILURES = "extraction_failures_total"
INSTRUMENT_TIMEOUTS = "extraction_timeouts_total"
INSTRUMENT_DURATION = "extraction_duration_seconds"
INSTRUMENT_IN_FLIGHT = "in_flight_requests"

UNREADABLE_ERROR_TYPE = "unreadable_document"

EXTRACTION_SPAN_NAME = "extraction"
ATTR_MIME_TYPE = "mime_type"
ATTR_DOCUMENT_SIZE_BYTES = "document_size_bytes"
ATTR_REASON = "reason"
ATTR_STATUS = "status"
ATTR_ERROR_TYPE = "error_type"

TRACES_PATH = "/v1/traces"
METRICS_PATH = "/v1/metrics"
LOGS_PATH = "/v1/logs"
