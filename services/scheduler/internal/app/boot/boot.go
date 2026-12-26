package boot

import (
	"context"
	"fmt"
	"os"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/app/server"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/config"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/router"
)

func IsLambdaEnvironment() bool {
	return os.Getenv("AWS_LAMBDA_RUNTIME_API") != ""
}

func Run() error {
	early := observability.NewLogger("info", "", "", "", nil, nil)
	zap.ReplaceGlobals(early)
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("boot: load config: %w", err)
	}

	lifecycle := NewLifecycle(early)
	defer lifecycle.Drain()

	bootCtx, cancel := context.WithTimeout(context.Background(), bootBudget)
	defer cancel()

	core, err := newCore(bootCtx, cfg, lifecycle)
	if err != nil {
		return err
	}

	scheduler, err := NewScheduler(cfg, core.Runner)
	if err != nil {
		return fmt.Errorf("boot: scheduler: %w", err)
	}
	defer scheduler.Stop()

	srv := NewHTTPServer(cfg, router.New(router.Dependencies{Telemetry: core.Obs, Logger: core.Logger}))
	if err := server.Run(srv, cfg.DrainTimeout, early); err != nil {
		return fmt.Errorf("server exited: %w", err)
	}
	return nil
}
