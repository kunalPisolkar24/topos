package otel

import "github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/observability"

const (
	defaultServiceName    = "chats"
	defaultServiceVersion = "dev"
	defaultSampleRatio    = 1.0
)

const (
	RPCStatusOK       = observability.RPCStatusOK
	RPCStatusInternal = observability.RPCStatusInternal
)

// Instrument names are frozen; a rename is a dashboard/alert migration, not an edit.
const (
	InstrumentRPCRequests          = "chats_rpc_requests_total"
	InstrumentRPCErrors            = "chats_rpc_errors_total"
	InstrumentRPCDuration          = "chats_rpc_duration_seconds"
	InstrumentCacheOperations      = "chats_cache_operations_total"
	InstrumentCacheDuration        = "chats_cache_operation_duration_seconds"
	InstrumentDatastoreOperations  = "chats_datastore_operations_total"
	InstrumentDatastoreDuration    = "chats_datastore_operation_duration_seconds"
	InstrumentRateLimitRefusals    = "chats_rate_limit_refusals_total"
	InstrumentValidationRejections = "chats_validation_rejections_total"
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
