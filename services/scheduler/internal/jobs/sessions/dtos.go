package sessions

type cleanupRequest struct {
	BatchLimit int `json:"batch_limit"`
}

type cleanupResponse struct {
	Deleted int `json:"deleted"`
}
