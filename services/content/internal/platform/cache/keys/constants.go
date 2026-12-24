package keys

import "time"

const prefix = "chats:"

const (
	lockSegment      = "lock:"
	flightSegment    = "flight:"
	missSegment      = "nf:"
	rateLimitSegment = "rate_limit:"
)

const (
	ChatMetaTTL = 10 * time.Minute
	ChatHeadTTL = 10 * time.Minute
	ChatListTTL = 5 * time.Minute
	NegativeTTL = time.Minute

	PostMetaTTL = 10 * time.Minute
	PostListTTL = 5 * time.Minute
)
