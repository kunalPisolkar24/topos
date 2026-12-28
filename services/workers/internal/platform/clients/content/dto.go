package content

import "time"

type Post struct {
	ID            string    `json:"id"`
	Title         string    `json:"title"`
	Body          string    `json:"body"`
	Tags          []string  `json:"tags"`
	Summary       string    `json:"summary"`
	SummaryStatus string    `json:"summary_status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type setSummaryRequest struct {
	Summary       string    `json:"summary"`
	BaseUpdatedAt time.Time `json:"base_updated_at"`
}

type markSummaryFailedRequest struct {
	BaseUpdatedAt time.Time `json:"base_updated_at"`
}

type summaryResponse struct {
	ID      string `json:"id"`
	Applied bool   `json:"applied"`
}
