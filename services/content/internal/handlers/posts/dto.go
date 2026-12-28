package posts

import (
	"time"

	postmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/posts"
)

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

type postResponse struct {
	ID            string    `json:"id"`
	Title         string    `json:"title"`
	Body          string    `json:"body"`
	Tags          []string  `json:"tags"`
	Summary       string    `json:"summary"`
	SummaryStatus string    `json:"summary_status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func postFromModel(post postmodels.Post) postResponse {
	tags := post.Tags
	if tags == nil {
		tags = []string{}
	}
	return postResponse{
		ID:            post.ID,
		Title:         post.Title,
		Body:          post.Body,
		Tags:          tags,
		Summary:       post.Summary,
		SummaryStatus: string(post.SummaryStatus),
		CreatedAt:     post.CreatedAt,
		UpdatedAt:     post.UpdatedAt,
	}
}
