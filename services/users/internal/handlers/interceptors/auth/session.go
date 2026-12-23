package auth

import (
	"context"
	"errors"
	"net/http"
	"time"

	connectrpc "connectrpc.com/connect"
	"github.com/google/uuid"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/apierrors"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	chatsconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/chats/usersv1connect"
	inferenceconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/inference/usersv1connect"
	paymentsconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/payments/usersv1connect"
	userconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/user/usersv1connect"
)

type userIDContextKey struct{}

func UserIDFrom(ctx context.Context) (uuid.UUID, bool) {
	userID, ok := ctx.Value(userIDContextKey{}).(uuid.UUID)
	return userID, ok
}

var authenticatedProcedures = map[string]bool{
	userconnect.UserServiceGetMeProcedure:                                    true,
	userconnect.UserServiceGetUsageProcedure:                                 true,
	userconnect.UserServiceLogoutProcedure:                                   true,
	userconnect.UserServiceLogoutAllProcedure:                                true,
	userconnect.UserServiceListSessionsProcedure:                             true,
	userconnect.UserServiceRevokeSessionProcedure:                            true,
	userconnect.UserServiceUpdateProfileProcedure:                            true,
	userconnect.UserServiceListLinkedAccountsProcedure:                       true,
	userconnect.UserServiceLinkOAuthAccountProcedure:                         true,
	chatsconnect.ChatServiceCreateChatProcedure:                              true,
	chatsconnect.ChatServiceGetChatProcedure:                                 true,
	chatsconnect.ChatServiceListChatsProcedure:                               true,
	chatsconnect.ChatServiceRenameChatProcedure:                              true,
	chatsconnect.ChatServiceDeleteChatProcedure:                              true,
	chatsconnect.ChatServiceSaveUserMessageProcedure:                         true,
	chatsconnect.ChatServiceSaveAnalysisMessageProcedure:                     true,
	chatsconnect.ChatServiceGetChatHistoryProcedure:                          true,
	inferenceconnect.InferenceServiceDetectProcedure:                         true,
	inferenceconnect.InferenceServiceAnalyzeDocumentProcedure:                true,
	paymentsconnect.PaymentServiceGetSubscriptionProcedure:                   true,
	paymentsconnect.PaymentServiceListTransactionsProcedure:                  true,
	paymentsconnect.PaymentServiceListPaymentMethodsProcedure:                true,
	paymentsconnect.PaymentServiceGetUpdatePaymentMethodTransactionProcedure: true,
	paymentsconnect.PaymentServiceGetTransactionInvoiceURLProcedure:          true,
	paymentsconnect.PaymentServiceCancelSubscriptionProcedure:                true,
	paymentsconnect.PaymentServicePauseSubscriptionProcedure:                 true,
	paymentsconnect.PaymentServiceResumeSubscriptionProcedure:                true,
	paymentsconnect.PaymentServiceRemoveScheduledChangeProcedure:             true,
	paymentsconnect.PaymentServiceUpdatePaymentAddressProcedure:              true,
}

func authenticateSession(ctx context.Context, header http.Header, sessions SessionLookup, telemetry observability.Telemetry) (context.Context, error) {
	refuse := func(err error) (context.Context, error) {
		recordAuthRefusal(telemetry, observability.AuthRefusalSession)
		return nil, err
	}
	id, err := SessionID(header)
	if err != nil {
		return refuse(err)
	}
	if sessions == nil {
		return refuse(apierrors.Unauthenticated())
	}

	lookup, err := sessions.GetSessionByID(ctx, id)
	if err != nil {
		if errors.Is(err, models.ErrInvalidToken) || errors.Is(err, models.ErrNotFound) {
			return refuse(apierrors.Unauthenticated())
		}
		return nil, apierrors.ConnectError(err)
	}
	if lookup.Session.RevokedAt.Valid || !lookup.Session.ExpiresAt.After(time.Now()) {
		return refuse(apierrors.Unauthenticated())
	}

	return context.WithValue(ctx, userIDContextKey{}, lookup.Session.UserID), nil
}

func NewUserAuthInterceptor(sessions SessionLookup, telemetry observability.Telemetry) connectrpc.UnaryInterceptorFunc {
	return func(next connectrpc.UnaryFunc) connectrpc.UnaryFunc {
		return func(ctx context.Context, req connectrpc.AnyRequest) (connectrpc.AnyResponse, error) {
			if !authenticatedProcedures[req.Spec().Procedure] {
				return next(ctx, req)
			}
			authedCtx, err := authenticateSession(ctx, req.Header(), sessions, telemetry)
			if err != nil {
				return nil, err
			}
			return next(authedCtx, req)
		}
	}
}

// NewUserAuthStreamingInterceptor is the streaming counterpart of
// NewUserAuthInterceptor; unary interceptors do not see streaming calls.
func NewUserAuthStreamingInterceptor(sessions SessionLookup, telemetry observability.Telemetry) connectrpc.Interceptor {
	return streamingInterceptorFunc(func(next connectrpc.StreamingHandlerFunc) connectrpc.StreamingHandlerFunc {
		return func(ctx context.Context, conn connectrpc.StreamingHandlerConn) error {
			if !authenticatedProcedures[conn.Spec().Procedure] {
				return next(ctx, conn)
			}
			authedCtx, err := authenticateSession(ctx, conn.RequestHeader(), sessions, telemetry)
			if err != nil {
				return err
			}
			return next(authedCtx, conn)
		}
	})
}
