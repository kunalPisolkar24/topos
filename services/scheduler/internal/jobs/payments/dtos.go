package payments

type batchRequest struct {
	BatchLimit int    `json:"batchLimit"`
	Lease      string `json:"lease"`
}

type batchResponse struct {
	Applied  int `json:"applied"`
	Stale    int `json:"stale"`
	Ignored  int `json:"ignored"`
	Retried  int `json:"retried"`
	Orphaned int `json:"orphaned"`
}

type sweepRequest struct {
	Environment string `json:"environment"`
	BatchLimit  int    `json:"batchLimit"`
	SweepTime   string `json:"sweepTime"`
}

type sweepResponse struct {
	Canceled int `json:"canceled"`
}

type cleanupRequest struct {
	OlderThan  string `json:"olderThan"`
	BatchLimit int    `json:"batchLimit"`
}

type cleanupResponse struct {
	Deleted int `json:"deleted"`
}
