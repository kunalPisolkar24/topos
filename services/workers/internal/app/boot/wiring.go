package boot

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"go.uber.org/zap"

	segmentiokafka "github.com/segmentio/kafka-go"

	"github.com/kunalPisolkar24/topos/services/workers/internal/config"
	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers"
	postconsumer "github.com/kunalPisolkar24/topos/services/workers/internal/consumers/posts"
	userinteractionsconsumer "github.com/kunalPisolkar24/topos/services/workers/internal/consumers/userinteractions"
	aiclient "github.com/kunalPisolkar24/topos/services/workers/internal/platform/clients/ai"
	contentclient "github.com/kunalPisolkar24/topos/services/workers/internal/platform/clients/content"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/kafka"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/kafka/mskauth"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/observability/otel"
)

type Core struct {
	Registry  *consumers.Registry
	DLQ       kafka.DLQPublisher
	Transport *segmentiokafka.Transport
	Dialer    *segmentiokafka.Dialer
	Obs       observability.Telemetry
	Logger    *zap.Logger
}

func newCore(ctx context.Context, cfg config.Config, flick string, lifecycle *Lifecycle) (*Core, error) {
	obs, logger, err := BootObservability(cfg, flick, lifecycle)
	if err != nil {
		return nil, fmt.Errorf("boot: observability: %w", err)
	}
	transportDeps := kafka.TransportDependencies{Auth: cfg.KafkaAuth}
	if cfg.KafkaAuth == kafka.AuthIAM {
		mechanism, err := mskauth.New(ctx)
		if err != nil {
			return nil, fmt.Errorf("boot: kafka sasl mechanism: %w", err)
		}
		transportDeps.SASLMechanism = mechanism
	}
	transport, err := kafka.NewTransport(transportDeps)
	if err != nil {
		return nil, fmt.Errorf("boot: kafka transport: %w", err)
	}
	dialer, err := kafka.NewDialer(transportDeps)
	if err != nil {
		return nil, fmt.Errorf("boot: kafka dialer: %w", err)
	}
	dlq := kafka.NewDLQWriter(kafka.DLQDependencies{
		Brokers:   cfg.KafkaBrokers,
		Topic:     cfg.KafkaDLQTopic,
		Transport: transport,
		Telemetry: obs,
	})
	if lifecycle != nil {
		lifecycle.Add("kafka dlq writer close", kafkaBudget, func(context.Context) error {
			return dlq.Close()
		})
	}
	content := contentclient.New(contentclient.Dependencies{
		BaseURL:   cfg.ContentBaseURL,
		APIKey:    cfg.ContentAPIKey,
		Telemetry: obs,
	})
	ai := aiclient.New(aiclient.Dependencies{
		BaseURL:   cfg.AIBaseURL,
		APIKey:    cfg.AIAPIKey,
		Telemetry: obs,
	})
	posts := postconsumer.New(postconsumer.Dependencies{
		Content: content,
		AI:      ai,
		Logger:  logger,
	})
	userInteractions := userinteractionsconsumer.New(userinteractionsconsumer.Dependencies{
		AI:     ai,
		Logger: logger,
	})
	registry := consumers.NewRegistry([]consumers.Registration{
		{
			Topic:    kafka.TopicPosts,
			GroupID:  cfg.KafkaGroupID,
			Consumer: posts,
		},
		{
			Topic:    kafka.TopicUserInteracted,
			GroupID:  cfg.KafkaUserInteractedGroupID,
			Consumer: userInteractions,
		},
	})
	return &Core{Registry: registry, DLQ: dlq, Transport: transport, Dialer: dialer, Obs: obs, Logger: logger}, nil
}
func BootObservability(cfg config.Config, flick string, lifecycle *Lifecycle) (observability.Telemetry, *zap.Logger, error) {
	obs, logger, err := otel.Boot(otel.Config{
		Endpoint:       cfg.OTelEndpoint,
		LicenseKey:     cfg.NewRelicKey,
		ServiceName:    cfg.OTelName,
		ServiceVersion: cfg.OTelVersion,
		SampleRatio:    cfg.OTelSampleRatio,
		Level:          cfg.LogLevel,
	}, flick)
	if err != nil {
		return nil, nil, err
	}
	if lifecycle != nil {
		lifecycle.Add("observability drain incomplete", telemetryBudget, obs.Shutdown)
	}
	return obs, logger, nil
}

func NewHTTPServer(cfg config.Config, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:    ":" + strconv.Itoa(cfg.Port),
		Handler: handler,
	}
}
