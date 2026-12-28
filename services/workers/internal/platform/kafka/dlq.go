package kafka

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/compress"

	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/observability"
)

type DLQWriter struct {
	writer    MessageWriter
	topic     string
	telemetry observability.Telemetry
}

func NewDLQWriter(deps DLQDependencies) *DLQWriter {
	writer := deps.Writer
	if writer == nil {
		realWriter := &kafka.Writer{
			Addr:         kafka.TCP(deps.Brokers...),
			Balancer:     &kafka.Hash{},
			MaxAttempts:  writerMaxAttempts,
			BatchSize:    writerBatchSize,
			BatchTimeout: writerBatchTimeout,
			WriteTimeout: writerWriteTimeout,
			RequiredAcks: kafka.RequireAll,
			Compression:  compress.Gzip,
		}
		if deps.Transport != nil {
			realWriter.Transport = deps.Transport
		}
		writer = realWriter
	}
	return &DLQWriter{writer: writer, topic: deps.Topic, telemetry: deps.Telemetry}
}

func (w *DLQWriter) Publish(ctx context.Context, msg Message, cause error) error {
	started := time.Now()
	code := observability.DownstreamOK
	defer func() {
		if w.telemetry != nil {
			w.telemetry.RecordDownstream(dlqPublishProcedure, code, time.Since(started))
		}
	}()

	publishCtx, cancel := context.WithTimeout(ctx, dlqPublishTimeout)
	defer cancel()
	out := kafka.Message{
		Topic:   w.topic,
		Key:     msg.Key,
		Value:   msg.Value,
		Headers: dlqHeaders(msg, cause),
	}
	if err := w.writer.WriteMessages(publishCtx, out); err != nil {
		code = observability.DownstreamUnavailable
		return fmt.Errorf("kafka: publish dead letter to %s: %w", w.topic, err)
	}
	return nil
}

func (w *DLQWriter) Close() error {
	return w.writer.Close()
}

func dlqHeaders(msg Message, cause error) []kafka.Header {
	keys := make([]string, 0, len(msg.Headers))
	for key := range msg.Headers {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	headers := make([]kafka.Header, 0, len(keys)+4)
	for _, key := range keys {
		headers = append(headers, kafka.Header{Key: key, Value: []byte(msg.Headers[key])})
	}
	headers = append(headers,
		kafka.Header{Key: HeaderError, Value: []byte(truncateRunes(cause.Error(), maxErrorHeaderChars))},
		kafka.Header{Key: HeaderOriginTopic, Value: []byte(msg.Topic)},
		kafka.Header{Key: HeaderOriginPartition, Value: []byte(strconv.Itoa(msg.Partition))},
		kafka.Header{Key: HeaderOriginOffset, Value: []byte(strconv.FormatInt(msg.Offset, 10))},
	)
	return headers
}

func truncateRunes(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return strings.TrimSpace(string(runes[:max]))
}
