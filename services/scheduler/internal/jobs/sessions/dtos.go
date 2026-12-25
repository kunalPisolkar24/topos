package sessions

type cleanupRequest struct {
	BatchLimit int `json:"batchLimit"`
}

type cleanupResponse struct {
	Deleted int `json:"deleted"`
}
