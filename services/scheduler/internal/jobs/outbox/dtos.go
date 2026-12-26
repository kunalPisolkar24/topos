package outbox

type claimRequest struct {
	ClaimedBy    string `json:"claimed_by"`
	LeaseSeconds int    `json:"lease_seconds"`
	Limit        int    `json:"limit"`
}

type markPublishedRequest struct {
	ClaimedBy string `json:"claimed_by"`
}

type markFailedRequest struct {
	ClaimedBy string `json:"claimed_by"`
	Error     string `json:"error"`
}

type claimResponse struct {
	Events []claimedEvent `json:"events"`
}

type claimedEvent struct {
	ID             string `json:"id"`
	Type           string `json:"type"`
	Topic          string `json:"topic"`
	Key            string `json:"key"`
	AggregateID    string `json:"aggregate_id"`
	Seq            int64  `json:"seq"`
	Payload        string `json:"payload"`
	Status         string `json:"status"`
	Attempts       int    `json:"attempts"`
	ReplayCount    int    `json:"replay_count"`
	NextAttemptAt  string `json:"next_attempt_at"`
	ClaimedBy      string `json:"claimed_by"`
	LeaseExpiresAt string `json:"lease_expires_at"`
	LastError      string `json:"last_error"`
	CreatedAt      string `json:"created_at"`
	PublishedAt    string `json:"published_at"`
}
