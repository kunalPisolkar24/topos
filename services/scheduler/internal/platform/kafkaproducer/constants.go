package kafkaproducer

import "time"

const (
	topicPosts                  = "posts"
	topicUserInteracted         = "user-interacted"
	defaultPostsPartitions      = 2
	defaultInteractedPartitions = 4

	postsMaxMessageBytes      = "4194304"
	userInteractedRetentionMs = "259200000"

	publishTimeout = 5 * time.Second
	ensureTimeout  = 5 * time.Second

	writerMaxAttempts  = 10
	writerBatchSize    = 100
	writerBatchTimeout = 10 * time.Millisecond
	writerReadTimeout  = 10 * time.Second
	writerWriteTimeout = 10 * time.Second

	kafkaPublishProcedure = "kafka_publish"
)
