package ai

import "time"

type IndexInput struct {
	PostID    string
	Title     string
	Body      string
	Summary   string
	Tags      []string
	CreatedAt time.Time
}

type InteractionInput struct {
	UserID string
	PostID string
	Kind   string
}

type summaryRequest struct {
	Text string `json:"text"`
}

type summaryResponse struct {
	Summary string `json:"summary"`
}

type indexRequest struct {
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Summary   string    `json:"summary"`
	Tags      []string  `json:"tags"`
	CreatedAt time.Time `json:"created_at"`
}

type interactionRequest struct {
	PostID string `json:"post_id"`
	Kind   string `json:"kind"`
}
