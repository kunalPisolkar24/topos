package router

import (
	connectrpc "connectrpc.com/connect"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/interceptors/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/interceptors/ratelimit"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/db"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	authconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/auth/usersv1connect"
	chatsconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/chats/usersv1connect"
	inferenceconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/inference/usersv1connect"
	paymentsconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/payments/usersv1connect"
	userconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/user/usersv1connect"
)

type Dependencies struct {
	Database            db.Database
	Auth                authconnect.AuthServiceHandler
	User                userconnect.UserServiceHandler
	Payment             paymentsconnect.PaymentServiceHandler
	PaymentWorker       paymentsconnect.PaymentWorkerServiceHandler
	Chat                chatsconnect.ChatServiceHandler
	Inference           inferenceconnect.InferenceServiceHandler
	APIKey              string
	Sessions            auth.SessionLookup
	RateLimiter         *ratelimit.RateLimiter
	ClientInfo          connectrpc.UnaryInterceptorFunc
	ClientInfoStreaming connectrpc.Interceptor
	Activity            connectrpc.UnaryInterceptorFunc
	Telemetry           observability.Telemetry
	Logger              *zap.Logger
}
