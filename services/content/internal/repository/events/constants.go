package events

const (
	eventsCollection   = "outbox_events"
	countersCollection = "outbox_counters"
)

const (
	DefaultClaimLimit = 100
	MaxClaimLimit     = 500
)

const secondsPerDay = 24 * 60 * 60
