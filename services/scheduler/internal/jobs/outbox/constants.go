package outbox

const (
	outboxClaimPath      = "/api/v1/outbox/claim"
	markPublishedPath    = "/api/v1/outbox/%s/mark-published"
	markFailedPath       = "/api/v1/outbox/%s/mark-failed"
	claimedByPrefix      = "scheduler"
	topicPosts           = "posts"
	topicUserInteracted  = "user-interacted"
	eventTypePostDeleted = "post.deleted"
	maxLastErrorChars    = 512
)
