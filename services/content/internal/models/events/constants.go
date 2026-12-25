package events

import "time"

const (
	TopicPosts          = "posts"
	TopicUserInteracted = "user-interacted"
)

const MaxAttempts = 10

const (
	PublishedRetentionDays = 30
	DeadRetentionDays      = 90
)

const (
	BaseBackoff = time.Second
	MaxBackoff  = 5 * time.Minute
)
