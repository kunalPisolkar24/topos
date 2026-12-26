package kafkaproducer

import (
	"context"

	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability"
)

type MessageWriter interface {
	WriteMessages(ctx context.Context, msgs ...kafka.Message) error
	Close() error
}

type TopicAdmin interface {
	Ensure(ctx context.Context, topics []TopicSpec) error
}

type TopicCreator func(ctx context.Context, configs []kafka.TopicConfig) (*kafka.CreateTopicsResponse, error)

type TopicMetadata func(ctx context.Context, names []string) (*kafka.MetadataResponse, error)

type Auth string

const (
	AuthPlain Auth = "plain"
	AuthIAM   Auth = "iam"
)

type Dependencies struct {
	Brokers                  []string
	PostsPartitions          int
	UserInteractedPartitions int
	Telemetry                observability.Telemetry
	Logger                   *zap.Logger
	Writer                   MessageWriter
	Admin                    TopicAdmin
	CreateTopics             TopicCreator
	TopicMetadata            TopicMetadata
	Auth                     Auth
	SASLMechanism            sasl.Mechanism
}
