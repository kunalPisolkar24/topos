package usersclient

import "github.com/kunalPisolkar24/topos/services/workers/internal/platform/observability"

const (
	apiKeyHeader        = "x-api-key"
	protocolHeader      = "Connect-Protocol-Version"
	protocolVersion     = "1"
	contentTypeJSON     = "application/json"
	maxResponseBytes    = 1 << 20
	maxErrorBodyBytes   = 256
	maxIdleConnsPerHost = 4
)

const ingestEventPath = "/users.v1.PaymentWorkerService/IngestEvent"

const codeInvalidArgument observability.DownstreamCode = "invalid_argument"
