package contentclient

const (
	apiKeyHeader        = "x-api-key"
	contentTypeJSON     = "application/json"
	maxResponseBytes    = 1 << 20
	maxErrorBodyBytes   = 256
	maxIdleConnsPerHost = 4
)
