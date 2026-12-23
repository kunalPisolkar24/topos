// Package services holds the contracts shared by the use cases and their callers.
package services

import (
	"context"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/emptypb"

	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
	paymentmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/payments"
	inferenceclient "github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/inference"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/paddle"
	chatv1 "github.com/kunalPisolkar24/detectAI/services/users/proto/chats"
	inferencev1 "github.com/kunalPisolkar24/detectAI/services/users/proto/inference"
)

type UserCacheInvalidator interface {
	Invalidate(ctx context.Context, id uuid.UUID) error
}

type AuthService interface {
	Register(ctx context.Context, in RegisterInput) (AuthSession, error)
	Login(ctx context.Context, in LoginInput) (AuthSession, error)
}

type UserService interface {
	GetMe(ctx context.Context, id uuid.UUID) (authmodels.User, error)
	Logout(ctx context.Context, userID, sessionID uuid.UUID) error
	UpdateProfile(ctx context.Context, userID uuid.UUID, firstName, lastName string) (authmodels.User, error)
	ListSessions(ctx context.Context, userID, currentID uuid.UUID) ([]authmodels.SessionSummary, error)
	RevokeSession(ctx context.Context, userID, sessionID uuid.UUID) error
	LogoutAll(ctx context.Context, userID uuid.UUID) error
	Cleanup(ctx context.Context, batchLimit int) (int, error)
}

type OAuthService interface {
	SignIn(ctx context.Context, in SignInInput) (AuthSession, error)
	ListLinkedAccounts(ctx context.Context, userID uuid.UUID) ([]authmodels.Identity, error)
	Link(ctx context.Context, in LinkInput) ([]authmodels.Identity, error)
}

type PaymentService interface {
	IngestEvent(ctx context.Context, event paymentmodels.PaymentEvent) (bool, error)
	ProcessBatch(ctx context.Context, in ProcessBatchInput) (PaymentBatchResult, error)
	Sweep(ctx context.Context, in SweepInput) (int, error)
	Cleanup(ctx context.Context, in CleanupInput) (int, error)
	GetSubscription(ctx context.Context, userID uuid.UUID) (SubscriptionView, error)
	ListTransactions(ctx context.Context, userID uuid.UUID, filter paymentmodels.TransactionFilter) ([]paymentmodels.PaymentTransaction, int64, int, int, error)
	ListPaymentMethods(ctx context.Context, userID uuid.UUID, environment string) ([]paymentmodels.PaymentMethod, error)
	GetInvoiceURL(ctx context.Context, userID uuid.UUID, transactionID, environment string) (paddle.InvoiceURL, error)
	GetUpdatePaymentMethodTransaction(ctx context.Context, userID uuid.UUID) (string, error)
	CancelSubscription(ctx context.Context, userID uuid.UUID, effectiveFrom EffectiveFrom) (SubscriptionView, error)
	PauseSubscription(ctx context.Context, userID uuid.UUID, opts PauseOptions) (SubscriptionView, error)
	ResumeSubscription(ctx context.Context, userID uuid.UUID, opts ResumeOptions) (SubscriptionView, error)
	RemoveScheduledChange(ctx context.Context, userID uuid.UUID) (SubscriptionView, error)
	UpdatePaymentAddress(ctx context.Context, userID uuid.UUID, in UpdatePaymentAddressInput) (SubscriptionView, error)
}

type UsageService interface {
	Check(ctx context.Context, userID uuid.UUID) error
	Charge(ctx context.Context, userID uuid.UUID)
	Usage(ctx context.Context, userID uuid.UUID) (UsageView, error)
}

type ChatsService interface {
	CreateChat(ctx context.Context, userID uuid.UUID, req *chatv1.CreateChatRequest) (*chatv1.Chat, error)
	GetChat(ctx context.Context, userID uuid.UUID, req *chatv1.GetChatRequest) (*chatv1.Chat, error)
	ListChats(ctx context.Context, userID uuid.UUID, req *chatv1.ListChatsRequest) (*chatv1.ListChatsResponse, error)
	RenameChat(ctx context.Context, userID uuid.UUID, req *chatv1.RenameChatRequest) (*chatv1.ChatSummary, error)
	DeleteChat(ctx context.Context, userID uuid.UUID, req *chatv1.DeleteChatRequest) (*emptypb.Empty, error)
	SaveUserMessage(ctx context.Context, userID uuid.UUID, req *chatv1.SaveUserMessageRequest) (*chatv1.Message, error)
	SaveAnalysisMessage(ctx context.Context, userID uuid.UUID, req *chatv1.SaveAnalysisMessageRequest) (*chatv1.Message, error)
	GetChatHistory(ctx context.Context, userID uuid.UUID, req *chatv1.GetChatHistoryRequest) (*chatv1.GetChatHistoryResponse, error)
}

type InferenceService interface {
	Detect(ctx context.Context, userID uuid.UUID, req *inferencev1.DetectRequest) (*inferencev1.DetectionResult, error)
	AnalyzeDocument(ctx context.Context, userID uuid.UUID, req *inferencev1.AnalyzeDocumentRequest) (inferenceclient.Stream, error)
}
