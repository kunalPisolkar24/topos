package interactionevents

type cleanupRequest struct {
	BatchLimit    int `json:"batch_limit"`
	RetentionDays int `json:"retention_days"`
}

type cleanupResponse struct {
	Deleted int `json:"deleted"`
}
