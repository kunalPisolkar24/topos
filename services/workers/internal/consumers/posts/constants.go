package posts

const (
	consumerName = "posts"

	headerEventType   = "event_type"
	headerOutboxID    = "outbox_id"
	headerAggregateID = "aggregate_id"

	eventPostCreated = "post.created"
	eventPostUpdated = "post.updated"
	eventPostDeleted = "post.deleted"

	summaryPending   = "PENDING"
	summaryCompleted = "COMPLETED"
	summaryFailed    = "FAILED"

	maxSummaryChars = 5000
)
