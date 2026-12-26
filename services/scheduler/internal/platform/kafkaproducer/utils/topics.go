package utils

import (
	"errors"
	"fmt"

	"github.com/segmentio/kafka-go"
)

func PartitionCounts(topics []kafka.Topic) map[string]int {
	actual := make(map[string]int, len(topics))
	for _, topic := range topics {
		actual[topic.Name] = len(topic.Partitions)
	}
	return actual
}

func TopicCreationErrors(errs map[string]error) error {
	var joined []error
	for name, topicErr := range errs {
		if topicErr == nil || errors.Is(topicErr, kafka.TopicAlreadyExists) {
			continue
		}
		joined = append(joined, fmt.Errorf("kafka: create topic %s: %w", name, topicErr))
	}
	if len(joined) > 0 {
		return errors.Join(joined...)
	}
	return nil
}
