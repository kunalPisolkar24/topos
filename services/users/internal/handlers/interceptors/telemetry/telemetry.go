// Package telemetry opens the procedure span and records the RPC outcome.
// It runs outermost in the chain, so refusals of the inner interceptors —
// the rate limit and the credential checks — are counted too.
package telemetry

import (
	"context"
	"time"

	"connectrpc.com/connect"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
)

func NewTelemetryInterceptor(obs observability.Telemetry) connect.UnaryInterceptorFunc {
	if obs == nil {
		obs = observability.NullTelemetry{}
	}
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			procedure := req.Spec().Procedure
			ctx, end := obs.TrackRPC(ctx, procedure)
			start := time.Now()
			status := observability.RPCStatusOK
			defer func() {
				if recovered := recover(); recovered != nil {
					obs.RecordRPC(procedure, observability.RPCStatusInternal, time.Since(start))
					end(observability.RPCStatusInternal)
					panic(recovered)
				}
				obs.RecordRPC(procedure, status, time.Since(start))
				end(status)
			}()
			response, err := next(ctx, req)
			if err != nil {
				status = observability.RPCStatus(connect.CodeOf(err).String())
			}
			return response, err
		}
	}
}

type streamingInterceptorFunc func(next connect.StreamingHandlerFunc) connect.StreamingHandlerFunc

func (f streamingInterceptorFunc) WrapUnary(next connect.UnaryFunc) connect.UnaryFunc {
	return next
}

func (f streamingInterceptorFunc) WrapStreamingClient(next connect.StreamingClientFunc) connect.StreamingClientFunc {
	return next
}

func (f streamingInterceptorFunc) WrapStreamingHandler(next connect.StreamingHandlerFunc) connect.StreamingHandlerFunc {
	return f(next)
}

// NewTelemetryStreamingInterceptor is the streaming counterpart of
// NewTelemetryInterceptor; the duration covers the whole stream.
func NewTelemetryStreamingInterceptor(obs observability.Telemetry) connect.Interceptor {
	if obs == nil {
		obs = observability.NullTelemetry{}
	}
	return streamingInterceptorFunc(func(next connect.StreamingHandlerFunc) connect.StreamingHandlerFunc {
		return func(ctx context.Context, conn connect.StreamingHandlerConn) error {
			procedure := conn.Spec().Procedure
			ctx, end := obs.TrackRPC(ctx, procedure)
			start := time.Now()
			status := observability.RPCStatusOK
			defer func() {
				if recovered := recover(); recovered != nil {
					obs.RecordRPC(procedure, observability.RPCStatusInternal, time.Since(start))
					end(observability.RPCStatusInternal)
					panic(recovered)
				}
				obs.RecordRPC(procedure, status, time.Since(start))
				end(status)
			}()
			err := next(ctx, conn)
			if err != nil {
				status = observability.RPCStatus(connect.CodeOf(err).String())
			}
			return err
		}
	})
}
