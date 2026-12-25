package boot

import (
	"context"
	"fmt"
	"os"

	awsload "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/workers/internal/app/server"
	"github.com/kunalPisolkar24/topos/services/workers/internal/config"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/queue"
	"github.com/kunalPisolkar24/topos/services/workers/internal/router"
)

// IsLambdaEnvironment reports whether the Lambda runtime injected its
// Runtime API endpoint — present only inside a Lambda execution environment.
func IsLambdaEnvironment() bool {
	return os.Getenv("AWS_LAMBDA_RUNTIME_API") != ""
}

// Run boots the persistent dev service: one poller per configured queue
// alongside the probe surface. The poller context is cancelled when the
// HTTP server returns (signal or failure), stopping its loop cleanly.
func Run() error {
	flick, err := config.DeploymentFlick()
	if err != nil {
		return fmt.Errorf("boot: deployment flick: %w", err)
	}
	early := observability.NewLogger("info", "", "", flick, nil, nil)
	zap.ReplaceGlobals(early)
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("boot: load config: %w", err)
	}

	lifecycle := NewLifecycle(early)
	defer lifecycle.Drain()

	bootCtx, cancel := context.WithTimeout(context.Background(), bootBudget)
	defer cancel()

	core, err := newCore(bootCtx, cfg, flick, lifecycle)
	if err != nil {
		return err
	}

	pollCtx, stopPollers := context.WithCancel(context.Background())
	defer stopPollers()
	if err := startPollers(pollCtx, cfg, core); err != nil {
		return fmt.Errorf("boot: pollers: %w", err)
	}

	srv := NewHTTPServer(cfg, router.New(core.Obs, core.Logger))
	if err := server.Run(srv, cfg.DrainTimeout, early); err != nil {
		return fmt.Errorf("server exited: %w", err)
	}
	return nil
}

func startPollers(ctx context.Context, cfg config.Config, core *Core) error {
	awsCfg, err := awsload.LoadDefaultConfig(ctx)
	if err != nil {
		return fmt.Errorf("load AWS config: %w", err)
	}
	var client queue.SQSClient = sqs.NewFromConfig(awsCfg)
	if cfg.SQSEndpoint != "" {
		endpoint := cfg.SQSEndpoint
		client = sqs.NewFromConfig(awsCfg, func(o *sqs.Options) {
			o.BaseEndpoint = &endpoint
		})
	}
	paymentsQueue := queue.NewSQSQueue(client, cfg.PaymentsQueueURL)
	poller := queue.NewPoller(queue.Dependencies{
		Queue:         paymentsQueue,
		Consumer:      core.Payments,
		BatchSize:     cfg.PollBatchSize,
		Wait:          cfg.PollWait,
		Backoff:       pollBackoff,
		IngestTimeout: cfg.IngestTimeout,
		Telemetry:     core.Obs,
		Logger:        core.Logger,
	})
	go poller.Run(ctx)
	return nil
}
