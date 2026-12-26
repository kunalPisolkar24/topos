package utils

import (
	"time"

	"github.com/segmentio/kafka-go"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/contracts"
)

func ToKafkaMessage(msg contracts.Message) kafka.Message {
	headers := make([]kafka.Header, 0, len(msg.Headers))
	for _, header := range msg.Headers {
		headers = append(headers, kafka.Header{Key: header.Key, Value: header.Value})
	}
	return kafka.Message{
		Topic:   msg.Topic,
		Key:     msg.Key,
		Value:   msg.Value,
		Headers: headers,
		Time:    time.Now(),
	}
}
