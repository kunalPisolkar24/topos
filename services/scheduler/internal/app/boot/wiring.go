package boot

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/config"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/contentclient"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/kafkaproducer"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/kafkaproducer/mskauth"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability/otel"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/runner"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/usersclient"
)

type Core struct {
	Runner *runner.Runner
	Obs    observability.Telemetry
	Logger *zap.Logger
}

func newCore(ctx context.Context, cfg config.Config, lifecycle *Lifecycle) (*Core, error) {
	obs, logger, err := BootObservability(cfg, lifecycle)
	if err != nil {
		return nil, fmt.Errorf("boot: observability: %w", err)
	}
	usersClient := usersclient.New(usersclient.Dependencies{
		BaseURL:   cfg.UsersBaseURL,
		APIKey:    cfg.UsersAPIKey,
		Telemetry: obs,
	})
	contentClient := contentclient.New(contentclient.Dependencies{
		BaseURL:   cfg.ContentBaseURL,
		APIKey:    cfg.ContentAPIKey,
		Telemetry: obs,
	})
	producerDeps := kafkaproducer.Dependencies{
		Brokers:                  cfg.KafkaBrokers,
		PostsPartitions:          cfg.KafkaPostsPartitions,
		UserInteractedPartitions: cfg.KafkaUserInteractedPartitions,
		Telemetry:                obs,
		Logger:                   logger,
		Auth:                     kafkaproducer.Auth(cfg.KafkaAuth),
	}
	if producerDeps.Auth == kafkaproducer.AuthIAM {
		mechanism, err := mskauth.New(ctx)
		if err != nil {
			return nil, fmt.Errorf("boot: kafka sasl mechanism: %w", err)
		}
		producerDeps.SASLMechanism = mechanism
	}
	producer, err := kafkaproducer.New(producerDeps)
	if err != nil {
		return nil, fmt.Errorf("boot: kafka producer: %w", err)
	}
	if lifecycle != nil {
		lifecycle.Add("kafka producer close", kafkaBudget, func(context.Context) error {
			return producer.Close()
		})
	}
	if err := producer.EnsureTopics(ctx); err != nil {
		logger.Warn("kafka topic ensure failed", zap.Error(err))
	}
	params := jobs.Parameters{
		SessionCleanupBatchLimit: cfg.SessionCleanupBatchLimit,
		OutboxBatchLimit:         cfg.OutboxBatchLimit,
		OutboxClaimLease:         cfg.OutboxClaimLease,
	}
	return &Core{
		Runner: runner.New(runner.Dependencies{
			Clients: jobs.Clients{
				Users:     usersClient,
				Content:   contentClient,
				Publisher: producer,
			},
			Registry:   jobs.NewRegistry(),
			Params:     params,
			Telemetry:  obs,
			Logger:     logger,
			JobTimeout: cfg.JobTimeout,
		}),
		Obs:    obs,
		Logger: logger,
	}, nil
}

func BootObservability(cfg config.Config, lifecycle *Lifecycle) (observability.Telemetry, *zap.Logger, error) {
	obs, logger, err := otel.Boot(otel.Config{
		Endpoint:       cfg.OTelEndpoint,
		LicenseKey:     cfg.NewRelicKey,
		ServiceName:    cfg.OTelName,
		ServiceVersion: cfg.OTelVersion,
		Environment:    cfg.DeploymentEnvironment,
		SampleRatio:    cfg.OTelSampleRatio,
		Level:          cfg.LogLevel,
	})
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
