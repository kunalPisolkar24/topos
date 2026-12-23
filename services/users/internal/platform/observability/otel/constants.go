package otel

import "github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"

const (
	RPCStatusOK       = observability.RPCStatusOK
	RPCStatusInternal = observability.RPCStatusInternal
)

// Instrument names are frozen; a rename is a dashboard/alert migration, not an edit.
const (
	InstrumentRPCRequests         = "users_rpc_requests_total"
	InstrumentRPCErrors           = "users_rpc_errors_total"
	InstrumentRPCDuration         = "users_rpc_duration_seconds"
	InstrumentCacheOperations     = "users_cache_operations_total"
	InstrumentCacheDuration       = "users_cache_operation_duration_seconds"
	InstrumentDatastoreOperations = "users_datastore_operations_total"
	InstrumentDatastoreDuration   = "users_datastore_operation_duration_seconds"
	InstrumentRateLimitRefusals   = "users_rate_limit_refusals_total"
	InstrumentAuthRefusals        = "users_auth_refusals_total"
	InstrumentDownstreamRequests  = "users_downstream_requests_total"
	InstrumentDownstreamDuration  = "users_downstream_duration_seconds"
	InstrumentUsageLimitRefusals  = "users_usage_limit_refusals_total"
	InstrumentUsageCharges        = "users_usage_charges_total"
	InstrumentPaymentEvents       = "users_payment_events_total"
)

const (
	attributeRPCSystem    = "rpc.system"
	attributeRPCService   = "rpc.service"
	attributeRPCMethod    = "rpc.method"
	attributeRPCErrorCode = "rpc.connect_rpc.error_code"

	rpcSystemConnectRPC = "connect_rpc"
)

const (
	defaultServiceName    = "users"
	defaultServiceVersion = "dev"
	defaultEnvironment    = "dev"
	defaultSampleRatio    = 1.0
)

// New Relic's OTLP shaping: the ingest license key rides the api-key header,
// never a user key.
const (
	tracesSignal  = "/v1/traces"
	metricsSignal = "/v1/metrics"
	logsSignal    = "/v1/logs"
)

const NewRelicKeyHeader = "api-key"
