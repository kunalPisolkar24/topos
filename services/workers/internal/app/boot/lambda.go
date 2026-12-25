package boot

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/aws"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/workers/internal/config"
	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers/contracts"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/processor"
)

// LambdaHandler builds the dependencies once at cold start and returns the
// per-invocation function. The SQS event source mapping owns polling,
// deletion of successes, and redelivery of returned failures.
func LambdaHandler() func(context.Context, events.SQSEvent) (events.SQSEventResponse, error) {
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
	return func(ctx context.Context, event events.SQSEvent) (events.SQSEventResponse, error) {
		defer func() {
			if err := core.Obs.Flush(ctx); err != nil {
				observability.FromContext(ctx, core.Logger).Warn("telemetry flush failed", zap.Error(err))
			}
		}()
		return handleBatch(ctx, core, cfg, event)
	}
}

func handleBatch(ctx context.Context, core *Core, cfg config.Config, event events.SQSEvent) (events.SQSEventResponse, error) {
	if len(event.Records) == 0 {
		return events.SQSEventResponse{}, nil
	}
	queueARN := event.Records[0].EventSourceARN
	consumer, ok := core.Registry.Lookup(queueARN)
	if !ok {
		observability.FromContext(ctx, core.Logger).Warn("lambda: no consumer registered for queue",
			zap.String("queue_arn", queueARN),
			zap.Int("records", len(event.Records)))
		return failures(event.Records), nil
	}

	msgs := make([]contracts.Message, 0, len(event.Records))
	for _, record := range event.Records {
		attrs := make(map[string]string, len(record.MessageAttributes))
		for name, value := range record.MessageAttributes {
			attrs[name] = aws.ToString(value.StringValue)
		}
		msgs = append(msgs, contracts.Message{
			ID: record.MessageId, SourceARN: queueARN, Body: []byte(record.Body), Attributes: attrs,
		})
	}

	started := time.Now()
	trackCtx, end := core.Obs.TrackJob(ctx, consumer.Name())
	failed := processor.Process(trackCtx, consumer, msgs, cfg.IngestTimeout, core.Logger)
	elapsed := time.Since(started)

	status := observability.JobSuccess
	if len(failed) > 0 {
		status = observability.JobError
		core.Obs.RecordFailure(consumer.Name(), observability.FailureMessageFailed)
	}
	core.Obs.RecordJob(consumer.Name(), status, elapsed)
	observability.FromContext(trackCtx, core.Logger).Info("batch completed",
		zap.String("consumer", consumer.Name()),
		zap.String("status", string(status)),
		zap.Int("messages", len(msgs)),
		zap.Int("succeeded", len(msgs)-len(failed)),
		zap.Int("failed", len(failed)),
		zap.Int64("duration_ms", elapsed.Milliseconds()))
	end()
	return batchFailures(failed), nil
}

func failures(records []events.SQSMessage) events.SQSEventResponse {
	ids := make([]string, 0, len(records))
	for _, record := range records {
		ids = append(ids, record.MessageId)
	}
	return batchFailures(ids)
}

func batchFailures(ids []string) events.SQSEventResponse {
	response := events.SQSEventResponse{}
	for _, id := range ids {
		response.BatchItemFailures = append(response.BatchItemFailures, events.SQSBatchItemFailure{ItemIdentifier: id})
	}
	return response
}

func failedHandler(err error) func(context.Context, events.SQSEvent) (events.SQSEventResponse, error) {
	return func(context.Context, events.SQSEvent) (events.SQSEventResponse, error) {
		return events.SQSEventResponse{}, err
	}
}
