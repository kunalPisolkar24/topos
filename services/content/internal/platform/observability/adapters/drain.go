package adapters

import "context"

func drain(ctx context.Context, provider interface{ Shutdown(context.Context) error }) error {
	drainCtx, cancel := context.WithTimeout(ctx, flushTimeout)
	defer cancel()
	return provider.Shutdown(drainCtx)
}
