package client

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	sessionsmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/sessions"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/device"
)

type clientInfoContextKey struct{}

func ClientInfoFrom(ctx context.Context) sessionsmodels.ClientInfo {
	info, _ := ctx.Value(clientInfoContextKey{}).(sessionsmodels.ClientInfo)
	return info
}

func clientInfo(header http.Header, peerAddr string) sessionsmodels.ClientInfo {
	raw := header.Get(clientUserAgentHeader)
	if raw == "" {
		raw = header.Get(userAgentHeader)
	}
	parsed := device.Describe(raw)
	return sessionsmodels.ClientInfo{
		IPAddress:      parseIP(IPFrom(header, peerAddr)),
		UserAgent:      raw,
		Browser:        parsed.Browser,
		BrowserVersion: parsed.Version,
		OS:             parsed.OS,
		DeviceType:     parsed.DeviceType,
	}
}

// Middleware captures client info from the request headers into ctx.
func Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		info := clientInfo(c.Request.Header, c.Request.RemoteAddr)
		ctx := context.WithValue(c.Request.Context(), clientInfoContextKey{}, info)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
