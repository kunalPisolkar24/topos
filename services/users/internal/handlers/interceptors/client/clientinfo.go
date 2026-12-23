package client

import (
	"context"
	"net/http"

	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"

	connectrpc "connectrpc.com/connect"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/device"
)

type clientInfoContextKey struct{}

func ClientInfoFrom(ctx context.Context) authmodels.ClientInfo {
	info, _ := ctx.Value(clientInfoContextKey{}).(authmodels.ClientInfo)
	return info
}

func clientInfo(header http.Header, peerAddr string) authmodels.ClientInfo {
	raw := header.Get(clientUserAgentHeader)
	if raw == "" {
		raw = header.Get(userAgentHeader)
	}
	parsed := device.Describe(raw)
	return authmodels.ClientInfo{
		IPAddress:      parseIP(IPFrom(header, peerAddr)),
		UserAgent:      raw,
		Browser:        parsed.Browser,
		BrowserVersion: parsed.Version,
		OS:             parsed.OS,
		DeviceType:     parsed.DeviceType,
	}
}

func NewClientInfoInterceptor() connectrpc.UnaryInterceptorFunc {
	return func(next connectrpc.UnaryFunc) connectrpc.UnaryFunc {
		return func(ctx context.Context, req connectrpc.AnyRequest) (connectrpc.AnyResponse, error) {
			info := clientInfo(req.Header(), req.Peer().Addr)
			return next(context.WithValue(ctx, clientInfoContextKey{}, info), req)
		}
	}
}

type streamingInterceptorFunc func(next connectrpc.StreamingHandlerFunc) connectrpc.StreamingHandlerFunc

func (f streamingInterceptorFunc) WrapUnary(next connectrpc.UnaryFunc) connectrpc.UnaryFunc {
	return next
}

func (f streamingInterceptorFunc) WrapStreamingClient(next connectrpc.StreamingClientFunc) connectrpc.StreamingClientFunc {
	return next
}

func (f streamingInterceptorFunc) WrapStreamingHandler(next connectrpc.StreamingHandlerFunc) connectrpc.StreamingHandlerFunc {
	return f(next)
}

// NewClientInfoStreamingInterceptor is the streaming counterpart of
// NewClientInfoInterceptor; unary interceptors do not see streaming calls.
func NewClientInfoStreamingInterceptor() connectrpc.Interceptor {
	return streamingInterceptorFunc(func(next connectrpc.StreamingHandlerFunc) connectrpc.StreamingHandlerFunc {
		return func(ctx context.Context, conn connectrpc.StreamingHandlerConn) error {
			info := clientInfo(conn.RequestHeader(), conn.Peer().Addr)
			return next(context.WithValue(ctx, clientInfoContextKey{}, info), conn)
		}
	})
}
