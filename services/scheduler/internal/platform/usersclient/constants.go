package usersclient

const (
	apiKeyHeader        = "x-api-key"
	protocolHeader      = "Connect-Protocol-Version"
	protocolVersion     = "1"
	contentTypeJSON     = "application/json"
	maxResponseBytes    = 1 << 20
	maxErrorBodyBytes   = 256
	maxIdleConnsPerHost = 4
)
