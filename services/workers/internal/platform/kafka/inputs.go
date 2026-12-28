package kafka

import (
	"context"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers"
	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers/contracts"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/observability"
)

type Fetcher interface {
	Fetch(ctx context.Context) (Message, error)
	Commit(ctx context.Context, msg Message) error
	Close() error
}

type DLQPublisher interface {
	Publish(ctx context.Context, msg Message, cause error) error
	Close() error
}

type MessageWriter interface {
	WriteMessages(ctx context.Context, msgs ...kafka.Message) error
	Close() error
}

type TransportDependencies struct {
	Auth          string
	SASLMechanism sasl.Mechanism
}

type ReaderDependencies struct {
	Brokers []string
	GroupID string
	Topic   string
	Dialer  *kafka.Dialer
}

type DLQDependencies struct {
	Brokers   []string
	Topic     string
	Transport *kafka.Transport
	Writer    MessageWriter
	Telemetry observability.Telemetry
}

type RunnerDependencies struct {
	Fetcher        Fetcher
	Consumer       contracts.Consumer
	DLQ            DLQPublisher
	MaxAttempts    int
	Backoff        time.Duration
	ProcessTimeout time.Duration
	Telemetry      observability.Telemetry
	Logger         *zap.Logger
}

type ESMDependencies struct {
	Registry       *consumers.Registry
	DLQ            DLQPublisher
	ProcessTimeout time.Duration
	Telemetry      observability.Telemetry
	Logger         *zap.Logger
}
