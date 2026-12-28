package kafka

import "github.com/kunalPisolkar24/topos/services/workers/internal/consumers/contracts"

type Message struct {
	Topic     string
	Partition int
	Offset    int64
	Key       []byte
	Value     []byte
	Headers   map[string]string
}

func (m Message) Contracts() contracts.Message {
	headers := make(map[string]string, len(m.Headers))
	for key, value := range m.Headers {
		headers[key] = value
	}
	return contracts.Message{
		Topic:     m.Topic,
		Partition: m.Partition,
		Offset:    m.Offset,
		Key:       m.Key,
		Value:     m.Value,
		Headers:   headers,
	}
}

type Failure struct {
	Topic     string
	Partition int
	Offset    int64
}
