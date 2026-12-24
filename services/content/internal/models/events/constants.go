package events

import "time"

// Topics the relay publishes events to. They are denormalized onto each
// event at construction so the relay never re-derives routing.
const (
	TopicPosts          = "posts"
	TopicUserInteracted = "user-interacted"
)

// MaxAttempts bounds publish retries: a failure that reaches it moves
// the event to DEAD instead of rescheduling.
const MaxAttempts = 10

// Retention windows for the outbox cleanup indexes (created by the
// repository layer). Only terminal states expire: PUBLISHED copies are
// redundant once Kafka holds the message, and DEAD events are kept
// longer for inspection and manual replay. PENDING and CLAIMED never
// expire — an undelivered event must not be silently deleted.
const (
	PublishedRetentionDays = 30
	DeadRetentionDays      = 90
)

// Backoff bounds for rescheduling a failed publish.
const (
	BaseBackoff = time.Second
	MaxBackoff  = 5 * time.Minute
)
