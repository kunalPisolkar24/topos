package posts

import "time"

type SummaryStatus string

const (
	SummaryStatusPending   SummaryStatus = "PENDING"
	SummaryStatusCompleted SummaryStatus = "COMPLETED"
	SummaryStatusFailed    SummaryStatus = "FAILED"
)

func (s SummaryStatus) Valid() bool {
	switch s {
	case SummaryStatusPending, SummaryStatusCompleted, SummaryStatusFailed:
		return true
	default:
		return false
	}
}

type Post struct {
	ID       string  `bson:"_id"`
	Title    string  `bson:"title"`
	Body     string  `bson:"body"`
	Slug     string  `bson:"slug"`
	ImageURL *string `bson:"image_url,omitempty"`
	AuthorID string  `bson:"author_id"`
	// ApprovedByID is the peer reviewer who approved the post into
	// existence. Empty for posts published directly without review.
	ApprovedByID  string        `bson:"approved_by_id,omitempty"`
	Tags          []string      `bson:"tags"`
	Summary       string        `bson:"summary"`
	SummaryStatus SummaryStatus `bson:"summary_status"`
	CreatedAt     time.Time     `bson:"created_at"`
	UpdatedAt     time.Time     `bson:"updated_at"`
}

// PostPage is one offset page of a post list, with the totals the
// caller needs to render page navigation.
type PostPage struct {
	Posts      []Post `json:"posts"`
	TotalPages int    `json:"total_pages"`
	TotalPosts int64  `json:"total_posts"`
	Page       int    `json:"page"`
}
