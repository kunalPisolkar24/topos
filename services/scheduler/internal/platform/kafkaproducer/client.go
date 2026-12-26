package kafkaproducer

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/compress"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/contracts"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability"
)

type Client struct {
	writer    MessageWriter
	admin     TopicAdmin
	topics    []TopicSpec
	telemetry observability.Telemetry
	mu        sync.Mutex
	ensured   bool
}

func New(deps Dependencies) (*Client, error) {
	transport, err := buildTransport(deps.Auth, deps.SASLMechanism)
	if err != nil {
		return nil, err
	}
	writer := deps.Writer
	if writer == nil {
		realWriter := &kafka.Writer{
			Addr:         kafka.TCP(deps.Brokers...),
			Balancer:     &kafka.Hash{},
			MaxAttempts:  writerMaxAttempts,
			BatchSize:    writerBatchSize,
			BatchTimeout: writerBatchTimeout,
			ReadTimeout:  writerReadTimeout,
			WriteTimeout: writerWriteTimeout,
			RequiredAcks: kafka.RequireAll,
			Compression:  compress.Gzip,
		}
		if transport != nil {
			realWriter.Transport = transport
		}
		writer = realWriter
	}
	admin := deps.Admin
	if admin == nil {
		admin = &kafkaAdmin{
			brokers:      deps.Brokers,
			logger:       deps.Logger,
			createTopics: deps.CreateTopics,
			metadata:     deps.TopicMetadata,
			transport:    transport,
		}
	}
	return &Client{
		writer:    writer,
		admin:     admin,
		topics:    topicSpecs(deps.PostsPartitions, deps.UserInteractedPartitions),
		telemetry: deps.Telemetry,
	}, nil
}

func (c *Client) Publish(ctx context.Context, msg contracts.Message) error {
	started := time.Now()
	code := observability.DownstreamOK
	defer func() {
		if c.telemetry != nil {
			c.telemetry.RecordDownstream(kafkaPublishProcedure, code, time.Since(started))
		}
	}()

	if err := c.EnsureTopics(ctx); err != nil {
		code = observability.DownstreamUnavailable
		return fmt.Errorf("kafka: ensure topics: %w", err)
	}

	headers := make([]kafka.Header, 0, len(msg.Headers))
	for _, header := range msg.Headers {
		headers = append(headers, kafka.Header{Key: header.Key, Value: header.Value})
	}

	publishCtx, cancel := context.WithTimeout(ctx, publishTimeout)
	defer cancel()
	if err := c.writer.WriteMessages(publishCtx, kafka.Message{
		Topic:   msg.Topic,
		Key:     msg.Key,
		Value:   msg.Value,
		Headers: headers,
		Time:    time.Now(),
	}); err != nil {
		code = observability.DownstreamUnavailable
		return fmt.Errorf("kafka: publish to %s: %w", msg.Topic, err)
	}
	return nil
}

func (c *Client) EnsureTopics(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.ensured {
		return nil
	}
	ensureCtx, cancel := context.WithTimeout(ctx, ensureTimeout)
	defer cancel()
	if err := c.admin.Ensure(ensureCtx, c.topics); err != nil {
		return err
	}
	c.ensured = true
	return nil
}

func (c *Client) Close() error {
	return c.writer.Close()
}
