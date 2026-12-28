package clients

const (
	apiKeyHeader      = "x-api-key"
	contentTypeJSON   = "application/json"
	maxResponseBytes  = 2 << 20
	maxErrorBodyBytes = 256
	maxIdleConns      = 4
)
