package keys

import "time"

const prefix = "chats:"

const (
	lockSegment   = "lock:"
	flightSegment = "flight:"
	missSegment   = "nf:"
)

const (
	ChatMetaTTL = 10 * time.Minute
	ChatHeadTTL = 10 * time.Minute
	ChatListTTL = 5 * time.Minute
	NegativeTTL = time.Minute
)
