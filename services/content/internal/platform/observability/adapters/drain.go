package adapters

import "context"

// drain shuts a started provider down under the flush timeout; callers
// nil their field first so a second Shutdown stays a no-op.
func drain(ctx context.Context, provider interface{ Shutdown(context.Context) error }) error {
	drainCtx, cancel := context.WithTimeout(ctx, flushTimeout)
	defer cancel()
	return provider.Shutdown(drainCtx)
}
