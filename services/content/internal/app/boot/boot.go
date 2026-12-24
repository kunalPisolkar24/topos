// Package boot assembles and runs the chats service.
package boot

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/content/internal/app/server"
	"github.com/kunalPisolkar24/topos/services/content/internal/config"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
)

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

	deps, err := NewDependencies(bootCtx, cfg, flick, lifecycle)
	if err != nil {
		return err
	}

	srv := NewHTTPServer(cfg, NewRouter(cfg, deps))
	if err := server.Run(srv, cfg.DrainTimeout, early); err != nil {
		return fmt.Errorf("server exited: %w", err)
	}
	return nil
}
