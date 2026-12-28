package boot

import (
	"context"
	"fmt"

	"github.com/aws/aws-lambda-go/events"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/workers/internal/config"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/kafka"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/observability"
)

type kafkaItemIdentifier struct {
	Partition string `json:"partition"`
	Offset    int64  `json:"offset"`
}

type kafkaBatchItemFailure struct {
	ItemIdentifier kafkaItemIdentifier `json:"itemIdentifier"`
}

type kafkaEventResponse struct {
	BatchItemFailures []kafkaBatchItemFailure `json:"batchItemFailures"`
}

func LambdaHandler() func(context.Context, events.KafkaEvent) (kafkaEventResponse, error) {
	flick, err := config.DeploymentFlick()
	if err != nil {
		return failedHandler(fmt.Errorf("boot: deployment flick: %w", err))
	}
	early := observability.NewLogger("info", "", "", flick, nil, nil)
	zap.ReplaceGlobals(early)
	cfg, err := config.Load()
	if err != nil {
		return failedHandler(fmt.Errorf("boot: load config: %w", err))
	}
	core, err := newCore(context.Background(), cfg, flick, nil)
	if err != nil {
		return failedHandler(err)
	}
	esm := kafka.NewESM(kafka.ESMDependencies{
		Registry:       core.Registry,
		DLQ:            core.DLQ,
		ProcessTimeout: cfg.KafkaProcessTimeout,
		Telemetry:      core.Obs,
		Logger:         core.Logger,
	})
	return func(ctx context.Context, event events.KafkaEvent) (kafkaEventResponse, error) {
		defer func() {
			if err := core.Obs.Flush(ctx); err != nil {
				observability.FromContext(ctx, core.Logger).Warn("telemetry flush failed", zap.Error(err))
			}
		}()
		response := kafkaEventResponse{BatchItemFailures: []kafkaBatchItemFailure{}}
		for _, failure := range esm.Handle(ctx, event) {
			response.BatchItemFailures = append(response.BatchItemFailures, kafkaBatchItemFailure{
				ItemIdentifier: kafkaItemIdentifier{
					Partition: fmt.Sprintf("%s-%d", failure.Topic, failure.Partition),
					Offset:    failure.Offset,
				},
			})
		}
		return response, nil
	}
}

func failedHandler(err error) func(context.Context, events.KafkaEvent) (kafkaEventResponse, error) {
	return func(context.Context, events.KafkaEvent) (kafkaEventResponse, error) {
		return kafkaEventResponse{}, err
	}
}
