package kafka

import "time"

const (
	AuthPlain = "plain"
	AuthIAM   = "iam"
)

const (
	TopicPosts          = "posts"
	TopicUserInteracted = "user-interacted"
)

const (
	readerMinBytes      = 1
	readerMaxBytes      = 10_000_000
	readerMaxWait       = 2 * time.Second
	dlqPublishProcedure = "kafka_dlq_publish"
	dlqPublishTimeout   = 5 * time.Second
	writerMaxAttempts   = 5
	writerBatchSize     = 10
	writerBatchTimeout  = 10 * time.Millisecond
	writerWriteTimeout  = 10 * time.Second
	maxErrorHeaderChars = 512
)

const (
	HeaderError           = "error"
	HeaderOriginTopic     = "origin_topic"
	HeaderOriginPartition = "origin_partition"
	HeaderOriginOffset    = "origin_offset"
)
