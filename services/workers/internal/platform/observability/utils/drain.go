package utils

import "context"

func Flush(ctx context.Context, provider interface{ ForceFlush(context.Context) error }) error {
	drain, cancel := context.WithTimeout(ctx, FlushTimeout)
	defer cancel()
	return provider.ForceFlush(drain)
}

func Shutdown(ctx context.Context, provider interface{ Shutdown(context.Context) error }) error {
	drain, cancel := context.WithTimeout(ctx, FlushTimeout)
	defer cancel()
	return provider.Shutdown(drain)
}
