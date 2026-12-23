package observability

import (
	"context"
	"errors"
	"io"
	"net/http"
	"time"

	"connectrpc.com/connect"
)

// NewDownstreamClientInterceptor times outbound Connect/gRPC calls and
// records them under the downstream service name.
func NewDownstreamClientInterceptor(telemetry Telemetry, service string) connect.Interceptor {
	return &downstreamInterceptor{telemetry: telemetry, service: service}
}

type downstreamInterceptor struct {
	telemetry Telemetry
	service   string
}

func (d *downstreamInterceptor) WrapUnary(next connect.UnaryFunc) connect.UnaryFunc {
	return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
		start := time.Now()
		resp, err := next(ctx, req)
		d.telemetry.RecordDownstream(d.service, methodOf(req.Spec().Procedure), downstreamCode(err), time.Since(start))
		return resp, err
	}
}

func (d *downstreamInterceptor) WrapStreamingClient(next connect.StreamingClientFunc) connect.StreamingClientFunc {
	return func(ctx context.Context, spec connect.Spec) connect.StreamingClientConn {
		return &downstreamStreamConn{
			inner:     next(ctx, spec),
			telemetry: d.telemetry,
			service:   d.service,
			procedure: methodOf(spec.Procedure),
			start:     time.Now(),
		}
	}
}

func (d *downstreamInterceptor) WrapStreamingHandler(next connect.StreamingHandlerFunc) connect.StreamingHandlerFunc {
	return next
}

func downstreamCode(err error) string {
	if err == nil || errors.Is(err, io.EOF) {
		return string(RPCStatusOK)
	}
	return connect.CodeOf(err).String()
}

type downstreamStreamConn struct {
	inner     connect.StreamingClientConn
	telemetry Telemetry
	service   string
	procedure string
	start     time.Time
	done      bool
}

func (c *downstreamStreamConn) finish(err error) {
	if c.done {
		return
	}
	c.done = true
	c.telemetry.RecordDownstream(c.service, c.procedure, downstreamCode(err), time.Since(c.start))
}

func (c *downstreamStreamConn) Spec() connect.Spec           { return c.inner.Spec() }
func (c *downstreamStreamConn) Peer() connect.Peer           { return c.inner.Peer() }
func (c *downstreamStreamConn) Send(msg any) error           { return c.inner.Send(msg) }
func (c *downstreamStreamConn) RequestHeader() http.Header   { return c.inner.RequestHeader() }
func (c *downstreamStreamConn) CloseRequest() error          { return c.inner.CloseRequest() }
func (c *downstreamStreamConn) ResponseHeader() http.Header  { return c.inner.ResponseHeader() }
func (c *downstreamStreamConn) ResponseTrailer() http.Header { return c.inner.ResponseTrailer() }
func (c *downstreamStreamConn) Receive(msg any) error {
	err := c.inner.Receive(msg)
	if err != nil {
		c.finish(err)
	}
	return err
}
func (c *downstreamStreamConn) CloseResponse() error {
	err := c.inner.CloseResponse()
	c.finish(err)
	return err
}
