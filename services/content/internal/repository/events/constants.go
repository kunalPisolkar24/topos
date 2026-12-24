package events

const (
	eventsCollection   = "outbox_events"
	countersCollection = "outbox_counters"
)

// Claim batch bounds: an unset or non-positive limit takes the
// default, and no single claim returns more than the cap.
const (
	DefaultClaimLimit = 100
	MaxClaimLimit     = 500
)

const secondsPerDay = 24 * 60 * 60
