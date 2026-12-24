// Package router wires the route surface onto the gin engine: the Connect
// chat service, gRPC health/reflection, and probes.
package router

import (
	connectrpc "connectrpc.com/connect"
	"connectrpc.com/grpchealth"
	"connectrpc.com/grpcreflect"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	chathandler "github.com/kunalPisolkar24/topos/services/content/internal/handlers/chats"
	auth "github.com/kunalPisolkar24/topos/services/content/internal/handlers/middlewares/auth"
	ratelimit "github.com/kunalPisolkar24/topos/services/content/internal/handlers/middlewares/ratelimit"
	telemetry "github.com/kunalPisolkar24/topos/services/content/internal/handlers/middlewares/telemetry"
	timeout "github.com/kunalPisolkar24/topos/services/content/internal/handlers/middlewares/timeout"
	"github.com/kunalPisolkar24/topos/services/content/internal/handlers/probes"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	chatv1connect "github.com/kunalPisolkar24/topos/services/content/proto/chats/chatv1connect"
)

func New(deps Dependencies) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	logger := deps.Logger
	if logger == nil {
		logger = zap.NewNop()
	}
	obs := deps.Telemetry
	if obs == nil {
		obs = observability.NullTelemetry{}
	}

	r := newEngine(logger, obs)
	v1 := r.Group("/api/v1")
	v1.GET("/health", probes.Health)
	v1.GET("/ready", probes.Ready(deps.Database))

	healthPath, healthHandler := grpchealth.NewHandler(grpchealth.NewStaticChecker("chats.v1.ChatService"))
	r.Any(healthPath+"*any", gin.WrapH(healthHandler))

	reflector := grpcreflect.NewStaticReflector(chatv1connect.ChatServiceName)
	reflectPath, reflectHandler := grpcreflect.NewHandlerV1(reflector)
	r.Any(reflectPath+"*any", gin.WrapH(reflectHandler))
	reflectPathAlpha, reflectHandlerAlpha := grpcreflect.NewHandlerV1Alpha(reflector)
	r.Any(reflectPathAlpha+"*any", gin.WrapH(reflectHandlerAlpha))

	chatPath, chatHandler := chatv1connect.NewChatServiceHandler(
		chathandler.New(deps.Chats),
		connectrpc.WithInterceptors(
			telemetry.NewTelemetryInterceptor(obs),
			timeout.NewTimeoutInterceptor(rpcTimeout),
			auth.NewAuthInterceptor(deps.APIKey, obs),
			ratelimit.NewRateLimitInterceptor(deps.RateLimiter, deps.Limits, logger, obs),
		),
	)
	r.Any(chatPath+"*any", gin.WrapH(chatHandler))

	return r
}
