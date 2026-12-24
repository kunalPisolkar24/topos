package otel

import "github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"

const (
	defaultServiceName    = "content"
	defaultServiceVersion = "dev"
	defaultSampleRatio    = 1.0
)

const (
	RPCStatusOK       = observability.RPCStatusOK
	RPCStatusInternal = observability.RPCStatusInternal
)

// Instrument names are frozen; a rename is a dashboard/alert migration, not an edit.
const (
	InstrumentRPCRequests          = "content_rpc_requests_total"
	InstrumentRPCErrors            = "content_rpc_errors_total"
	InstrumentRPCDuration          = "content_rpc_duration_seconds"
	InstrumentCacheOperations      = "content_cache_operations_total"
	InstrumentCacheDuration        = "content_cache_operation_duration_seconds"
	InstrumentDatastoreOperations  = "content_datastore_operations_total"
	InstrumentDatastoreDuration    = "content_datastore_operation_duration_seconds"
	InstrumentRateLimitRefusals    = "content_rate_limit_refusals_total"
	InstrumentValidationRejections = "content_validation_rejections_total"
)

const (
	attributeRPCSystem    = "rpc.system"
	attributeRPCService   = "rpc.service"
	attributeRPCMethod    = "rpc.method"
	attributeRPCErrorCode = "rpc.connect_rpc.error_code"

	rpcSystemConnectRPC = "connect_rpc"
)

// New Relic's OTLP shaping: the ingest license key rides the api-key header,
// never a user key.
const (
	tracesSignal  = "/v1/traces"
	metricsSignal = "/v1/metrics"
	logsSignal    = "/v1/logs"
)

const NewRelicKeyHeader = "api-key"
