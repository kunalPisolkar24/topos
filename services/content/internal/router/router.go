package router

import (
	"time"

	connectrpc "connectrpc.com/connect"
	"connectrpc.com/grpchealth"
	"connectrpc.com/grpcreflect"
	"github.com/gin-contrib/zap"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	chathandler "github.com/kunalPisolkar24/topos/services/content/internal/handlers/chat"
	auth "github.com/kunalPisolkar24/topos/services/content/internal/handlers/interceptors/auth"
	ratelimit "github.com/kunalPisolkar24/topos/services/content/internal/handlers/interceptors/ratelimit"
	telemetry "github.com/kunalPisolkar24/topos/services/content/internal/handlers/interceptors/telemetry"
	timeout "github.com/kunalPisolkar24/topos/services/content/internal/handlers/interceptors/timeout"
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
	// The trace middleware is registered first so its span brackets the
	// recovery: a panic the recovery absorbs would otherwise leave the span
	// open and the crash untraced.
	r := gin.New()
	observability.Wire(deps.Telemetry, r)
	r.Use(ginzap.GinzapWithConfig(logger, &ginzap.Config{
		TimeFormat: time.RFC3339,
		UTC:        true,
		SkipPaths:  []string{"/api/v1/health", "/api/v1/ready"},
	}), ginzap.RecoveryWithZap(logger, true))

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
		chathandler.New(deps.Service),
		connectrpc.WithInterceptors(
			telemetry.NewTelemetryInterceptor(deps.Telemetry),
			timeout.NewTimeoutInterceptor(rpcTimeout),
			auth.NewAuthInterceptor(deps.APIKey, deps.Telemetry),
			ratelimit.NewRateLimitInterceptor(deps.RateLimiter, deps.Limits, logger, deps.Telemetry),
		),
	)
	r.Any(chatPath+"*any", gin.WrapH(chatHandler))

	return r
}
