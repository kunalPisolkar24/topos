package kafka

import (
	"context"
	"encoding/base64"
	"sort"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers"
	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers/contracts"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/observability"
)

type ESM struct {
	registry       *consumers.Registry
	dlq            DLQPublisher
	processTimeout time.Duration
	telemetry      observability.Telemetry
	logger         *zap.Logger
}

func NewESM(deps ESMDependencies) *ESM {
	telemetry := deps.Telemetry
	if telemetry == nil {
		telemetry = observability.NullTelemetry{}
	}
	logger := deps.Logger
	if logger == nil {
		logger = zap.NewNop()
	}
	return &ESM{
		registry:       deps.Registry,
		dlq:            deps.DLQ,
		processTimeout: deps.ProcessTimeout,
		telemetry:      telemetry,
		logger:         logger,
	}
}

func (e *ESM) Handle(ctx context.Context, event events.KafkaEvent) []Failure {
	keys := make([]string, 0, len(event.Records))
	for key := range event.Records {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	var failures []Failure
	for _, key := range keys {
		failures = append(failures, e.handlePartitionGroup(ctx, event.Records[key])...)
	}
	return failures
}

func (e *ESM) handlePartitionGroup(ctx context.Context, records []events.KafkaRecord) []Failure {
	if len(records) == 0 {
		return nil
	}
	sorted := make([]events.KafkaRecord, len(records))
	copy(sorted, records)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].Partition != sorted[j].Partition {
			return sorted[i].Partition < sorted[j].Partition
		}
		return sorted[i].Offset < sorted[j].Offset
	})

	topic := sorted[0].Topic
	consumer, ok := e.registry.Lookup(topic)
	if !ok {
		e.logger.Warn("kafka: no consumer registered for topic",
			zap.String("topic", topic),
			zap.Int("records", len(sorted)))
		return firstFailures(sorted)
	}

	var failures []Failure
	for i := 0; i < len(sorted); i++ {
		record := sorted[i]
		msg := fromKafkaRecord(record)
		err := processOne(ctx, e.telemetry, e.logger, consumer, msg.Contracts(), e.processTimeout)
		if err == nil {
			continue
		}
		if contracts.IsPermanent(err) && e.dlq != nil {
			if publishErr := e.dlq.Publish(ctx, msg, err); publishErr == nil {
				continue
			}
		}
		failures = append(failures, Failure{Topic: record.Topic, Partition: int(record.Partition), Offset: record.Offset})
		for i < len(sorted) && sorted[i].Partition == record.Partition {
			i++
		}
		i--
	}
	return failures
}

func firstFailures(records []events.KafkaRecord) []Failure {
	seen := make(map[int64]bool)
	var failures []Failure
	for _, record := range records {
		if seen[record.Partition] {
			continue
		}
		seen[record.Partition] = true
		failures = append(failures, Failure{Topic: record.Topic, Partition: int(record.Partition), Offset: record.Offset})
	}
	return failures
}

func fromKafkaRecord(record events.KafkaRecord) Message {
	headers := make(map[string]string, len(record.Headers))
	for _, header := range record.Headers {
		for name, value := range header {
			headers[name] = string(value)
		}
	}
	return Message{
		Topic:     record.Topic,
		Partition: int(record.Partition),
		Offset:    record.Offset,
		Key:       decodeBase64(record.Key),
		Value:     decodeBase64(record.Value),
		Headers:   headers,
	}
}

func decodeBase64(encoded string) []byte {
	if encoded == "" {
		return nil
	}
	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return []byte(encoded)
	}
	return decoded
}
