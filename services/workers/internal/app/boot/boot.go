package boot

import (
	"context"
	"fmt"
	"os"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/workers/internal/app/server"
	"github.com/kunalPisolkar24/topos/services/workers/internal/config"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/workers/internal/router"
)

func IsLambdaEnvironment() bool {
	return os.Getenv("AWS_LAMBDA_RUNTIME_API") != ""
}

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

	srv := NewHTTPServer(cfg, router.New(core.Obs, core.Logger))
	if err := server.Run(srv, cfg.DrainTimeout, early); err != nil {
		return fmt.Errorf("server exited: %w", err)
	}
	return nil
}
