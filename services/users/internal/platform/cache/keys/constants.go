package keys

import "time"

const (
	UserTTL         = time.Hour
	EmailTTL        = time.Hour
	SessionTTL      = 5 * time.Minute
	SessionEpochTTL = 24 * time.Hour
	NegativeTTL     = time.Minute
	SessionTouchTTL = 6 * time.Hour
	GeoIPTTL        = 24 * time.Hour
	SubscriptionTTL = 5 * time.Minute

	keyPrefix        = "users:"
	lockSegment      = "lock:"
	missSegment      = "nf:"
	flightSegment    = "flight:"
	rateLimitSegment = "rate_limit:"
	geoIPSegment     = "geo:"
	touchSegment     = "session_touch:"
	hashLength       = 16
)
