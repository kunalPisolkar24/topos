package kafka

import (
	"context"

	"github.com/segmentio/kafka-go"
)

type ReaderFetcher struct {
	reader *kafka.Reader
}

func NewReaderFetcher(deps ReaderDependencies) *ReaderFetcher {
	cfg := kafka.ReaderConfig{
		Brokers:     deps.Brokers,
		GroupID:     deps.GroupID,
		GroupTopics: []string{deps.Topic},
		MinBytes:    readerMinBytes,
		MaxBytes:    readerMaxBytes,
		MaxWait:     readerMaxWait,
	}
	if deps.Dialer != nil {
		cfg.Dialer = deps.Dialer
	}
	return &ReaderFetcher{reader: kafka.NewReader(cfg)}
}

func (f *ReaderFetcher) Fetch(ctx context.Context) (Message, error) {
	msg, err := f.reader.FetchMessage(ctx)
	if err != nil {
		return Message{}, err
	}
	return fromKafkaMessage(msg), nil
}

func (f *ReaderFetcher) Commit(ctx context.Context, msg Message) error {
	return f.reader.CommitMessages(ctx, kafka.Message{
		Topic:     msg.Topic,
		Partition: msg.Partition,
		Offset:    msg.Offset,
	})
}

func (f *ReaderFetcher) Close() error {
	return f.reader.Close()
}

func fromKafkaMessage(msg kafka.Message) Message {
	headers := make(map[string]string, len(msg.Headers))
	for _, header := range msg.Headers {
		headers[header.Key] = string(header.Value)
	}
	return Message{
		Topic:     msg.Topic,
		Partition: msg.Partition,
		Offset:    msg.Offset,
		Key:       msg.Key,
		Value:     msg.Value,
		Headers:   headers,
	}
}
