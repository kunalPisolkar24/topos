// Package router wires the route surface onto the gin engine.
package router

import (
	"time"

	connectrpc "connectrpc.com/connect"
	"github.com/gin-contrib/zap"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/interceptors/auth"
	telemetryintercept "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/interceptors/telemetry"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/probes"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	authconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/auth/usersv1connect"
	chatsconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/chats/usersv1connect"
	inferenceconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/inference/usersv1connect"
	paymentsconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/payments/usersv1connect"
	userconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/user/usersv1connect"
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

	interceptors := connectrpc.WithInterceptors(
		telemetryintercept.NewTelemetryInterceptor(deps.Telemetry),
		telemetryintercept.NewTelemetryStreamingInterceptor(deps.Telemetry),
		auth.NewAPIKeyInterceptor(deps.APIKey, deps.Telemetry),
		auth.NewAPIKeyStreamingInterceptor(deps.APIKey, deps.Telemetry),
		deps.ClientInfo,
		deps.ClientInfoStreaming,
		auth.NewUserAuthInterceptor(deps.Sessions, deps.Telemetry),
		auth.NewUserAuthStreamingInterceptor(deps.Sessions, deps.Telemetry),
		deps.Activity,
		deps.RateLimiter.Unary(),
		deps.RateLimiter.Streaming(),
	)

	authPath, authServe := authconnect.NewAuthServiceHandler(deps.Auth, interceptors)
	r.Any(authPath+"*any", gin.WrapH(authServe))

	userPath, userHandler := userconnect.NewUserServiceHandler(deps.User, interceptors)
	r.Any(userPath+"*any", gin.WrapH(userHandler))

	paymentPath, paymentHandler := paymentsconnect.NewPaymentServiceHandler(deps.Payment, interceptors)
	r.Any(paymentPath+"*any", gin.WrapH(paymentHandler))

	paymentWorkerPath, paymentWorkerHandler := paymentsconnect.NewPaymentWorkerServiceHandler(deps.PaymentWorker, interceptors)
	r.Any(paymentWorkerPath+"*any", gin.WrapH(paymentWorkerHandler))

	chatPath, chatHandler := chatsconnect.NewChatServiceHandler(deps.Chat, interceptors)
	r.Any(chatPath+"*any", gin.WrapH(chatHandler))

	inferencePath, inferenceHandler := inferenceconnect.NewInferenceServiceHandler(deps.Inference, interceptors)
	r.Any(inferencePath+"*any", gin.WrapH(inferenceHandler))

	return r
}
