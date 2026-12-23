package payments

import (
	"context"
	"database/sql"
	"errors"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/apierrors"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	authintercept "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/interceptors/auth"
	paymentmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/payments"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
	paymentsvc "github.com/kunalPisolkar24/detectAI/services/users/internal/services/payments"
	paymentsconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/payments/usersv1connect"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type PaymentHandler struct {
	payments services.PaymentService
}

var _ paymentsconnect.PaymentServiceHandler = (*PaymentHandler)(nil)

func NewPayment(deps Dependencies) *PaymentHandler {
	return &PaymentHandler{payments: deps.Payments}
}

func (p *PaymentHandler) GetSubscription(ctx context.Context, req *Request[GetSubscriptionRequest]) (*Response[GetSubscriptionResponse], error) {
	if p.payments == nil {
		return nil, apierrors.Unimplemented()
	}
	userID, err := userIDFrom(ctx)
	if err != nil {
		return nil, err
	}
	view, err := p.payments.GetSubscription(ctx, userID)
	if err != nil {
		return nil, apierrors.ConnectError(err)
	}
	return connect.NewResponse(&GetSubscriptionResponse{Subscription: subscriptionProto(view)}), nil
}

func (p *PaymentHandler) ListTransactions(ctx context.Context, req *Request[ListTransactionsRequest]) (*Response[ListTransactionsResponse], error) {
	if p.payments == nil {
		return nil, apierrors.Unimplemented()
	}
	userID, err := userIDFrom(ctx)
	if err != nil {
		return nil, err
	}
	filter := paymentmodels.TransactionFilter{
		Environment:     req.Msg.GetEnvironment(),
		Statuses:        req.Msg.GetStatuses(),
		InvoiceContains: req.Msg.GetInvoiceContains(),
		Offset:          int(req.Msg.GetOffset()),
		Limit:           int(req.Msg.GetPageSize()),
	}
	if req.Msg.GetBilledFrom() != nil {
		filter.BilledFrom = sql.NullTime{Time: req.Msg.GetBilledFrom().AsTime(), Valid: true}
	}
	if req.Msg.GetBilledTo() != nil {
		filter.BilledTo = sql.NullTime{Time: req.Msg.GetBilledTo().AsTime(), Valid: true}
	}
	rows, total, offset, pageSize, err := p.payments.ListTransactions(ctx, userID, filter)
	if err != nil {
		return nil, apierrors.ConnectError(err)
	}
	items := make([]*PaymentTransaction, 0, len(rows))
	for _, row := range rows {
		items = append(items, transactionProto(row))
	}
	return connect.NewResponse(&ListTransactionsResponse{
		Transactions: items,
		TotalCount:   total,
		Offset:       int32(offset),
		PageSize:     int32(pageSize),
	}), nil
}

func (p *PaymentHandler) ListPaymentMethods(ctx context.Context, req *Request[ListPaymentMethodsRequest]) (*Response[ListPaymentMethodsResponse], error) {
	if p.payments == nil {
		return nil, apierrors.Unimplemented()
	}
	userID, err := userIDFrom(ctx)
	if err != nil {
		return nil, err
	}
	methods, err := p.payments.ListPaymentMethods(ctx, userID, req.Msg.GetEnvironment())
	if err != nil {
		return nil, apierrors.ConnectError(err)
	}
	items := make([]*PaymentMethod, 0, len(methods))
	for _, method := range methods {
		items = append(items, paymentMethodProto(method))
	}
	return connect.NewResponse(&ListPaymentMethodsResponse{PaymentMethods: items}), nil
}

func (p *PaymentHandler) GetTransactionInvoiceURL(ctx context.Context, req *Request[GetTransactionInvoiceURLRequest]) (*Response[GetTransactionInvoiceURLResponse], error) {
	if p.payments == nil {
		return nil, apierrors.Unimplemented()
	}
	userID, err := userIDFrom(ctx)
	if err != nil {
		return nil, err
	}
	invoice, err := p.payments.GetInvoiceURL(ctx, userID, req.Msg.GetTransactionId(), req.Msg.GetEnvironment())
	if err != nil {
		if errors.Is(err, paymentsvc.ErrInvoiceUnavailable) {
			return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("invoice unavailable"))
		}
		return nil, apierrors.ConnectError(err)
	}
	return connect.NewResponse(&GetTransactionInvoiceURLResponse{
		Url:       invoice.URL,
		ExpiresAt: timestamppb.New(invoice.ExpiresAt),
	}), nil
}

func (p *PaymentHandler) GetUpdatePaymentMethodTransaction(ctx context.Context, req *Request[GetUpdatePaymentMethodTransactionRequest]) (*Response[GetUpdatePaymentMethodTransactionResponse], error) {
	if p.payments == nil {
		return nil, apierrors.Unimplemented()
	}
	userID, err := userIDFrom(ctx)
	if err != nil {
		return nil, err
	}
	transactionID, err := p.payments.GetUpdatePaymentMethodTransaction(ctx, userID)
	if err != nil {
		return nil, mutationError(err)
	}
	return connect.NewResponse(&GetUpdatePaymentMethodTransactionResponse{TransactionId: transactionID}), nil
}

func (p *PaymentHandler) CancelSubscription(ctx context.Context, req *Request[CancelSubscriptionRequest]) (*Response[CancelSubscriptionResponse], error) {
	if p.payments == nil {
		return nil, apierrors.Unimplemented()
	}
	effectiveFrom, err := effectiveFromProto(req.Msg.GetEffectiveFrom())
	if err != nil {
		return nil, err
	}
	userID, err := userIDFrom(ctx)
	if err != nil {
		return nil, err
	}
	view, err := p.payments.CancelSubscription(ctx, userID, effectiveFrom)
	if err != nil {
		return nil, mutationError(err)
	}
	return connect.NewResponse(&CancelSubscriptionResponse{Subscription: subscriptionProto(view)}), nil
}

func (p *PaymentHandler) PauseSubscription(ctx context.Context, req *Request[PauseSubscriptionRequest]) (*Response[PauseSubscriptionResponse], error) {
	if p.payments == nil {
		return nil, apierrors.Unimplemented()
	}
	effectiveFrom, err := effectiveFromProto(req.Msg.GetEffectiveFrom())
	if err != nil {
		return nil, err
	}
	onResume, err := onResumeProto(req.Msg.GetOnResume())
	if err != nil {
		return nil, err
	}
	opts := services.PauseOptions{EffectiveFrom: effectiveFrom, OnResume: onResume}
	if req.Msg.GetResumeAt() != nil {
		opts.ResumeAt = req.Msg.GetResumeAt().AsTime()
	}
	userID, err := userIDFrom(ctx)
	if err != nil {
		return nil, err
	}
	view, err := p.payments.PauseSubscription(ctx, userID, opts)
	if err != nil {
		return nil, mutationError(err)
	}
	return connect.NewResponse(&PauseSubscriptionResponse{Subscription: subscriptionProto(view)}), nil
}

func (p *PaymentHandler) ResumeSubscription(ctx context.Context, req *Request[ResumeSubscriptionRequest]) (*Response[ResumeSubscriptionResponse], error) {
	if p.payments == nil {
		return nil, apierrors.Unimplemented()
	}
	onResume, err := onResumeProto(req.Msg.GetOnResume())
	if err != nil {
		return nil, err
	}
	opts := services.ResumeOptions{OnResume: onResume}
	switch effectiveFrom := req.Msg.GetEffectiveFrom().(type) {
	case *ResumeSubscriptionRequest_Immediately:
		opts.Immediate = true
	case *ResumeSubscriptionRequest_At:
		if effectiveFrom.At == nil {
			return nil, invalidPaymentArgument()
		}
		opts.At = effectiveFrom.At.AsTime()
	default:
		return nil, invalidPaymentArgument()
	}
	userID, err := userIDFrom(ctx)
	if err != nil {
		return nil, err
	}
	view, err := p.payments.ResumeSubscription(ctx, userID, opts)
	if err != nil {
		return nil, mutationError(err)
	}
	return connect.NewResponse(&ResumeSubscriptionResponse{Subscription: subscriptionProto(view)}), nil
}

func (p *PaymentHandler) RemoveScheduledChange(ctx context.Context, req *Request[RemoveScheduledChangeRequest]) (*Response[RemoveScheduledChangeResponse], error) {
	if p.payments == nil {
		return nil, apierrors.Unimplemented()
	}
	userID, err := userIDFrom(ctx)
	if err != nil {
		return nil, err
	}
	view, err := p.payments.RemoveScheduledChange(ctx, userID)
	if err != nil {
		return nil, mutationError(err)
	}
	return connect.NewResponse(&RemoveScheduledChangeResponse{Subscription: subscriptionProto(view)}), nil
}

func (p *PaymentHandler) UpdatePaymentAddress(ctx context.Context, req *Request[UpdatePaymentAddressRequest]) (*Response[UpdatePaymentAddressResponse], error) {
	if p.payments == nil {
		return nil, apierrors.Unimplemented()
	}
	userID, err := userIDFrom(ctx)
	if err != nil {
		return nil, err
	}
	view, err := p.payments.UpdatePaymentAddress(ctx, userID, services.UpdatePaymentAddressInput{
		FirstLine:   req.Msg.GetFirstLine(),
		SecondLine:  req.Msg.GetSecondLine(),
		Region:      req.Msg.GetRegion(),
		City:        req.Msg.GetCity(),
		PostalCode:  req.Msg.GetPostalCode(),
		CountryCode: req.Msg.GetCountryCode(),
	})
	if err != nil {
		return nil, mutationError(err)
	}
	return connect.NewResponse(&UpdatePaymentAddressResponse{Subscription: subscriptionProto(view)}), nil
}

func effectiveFromProto(value SubscriptionEffectiveFrom) (services.EffectiveFrom, error) {
	switch value {
	case SubscriptionEffectiveFrom_SUBSCRIPTION_EFFECTIVE_FROM_UNSPECIFIED,
		SubscriptionEffectiveFrom_SUBSCRIPTION_EFFECTIVE_FROM_NEXT_BILLING_PERIOD:
		return services.EffectiveFromNextBillingPeriod, nil
	case SubscriptionEffectiveFrom_SUBSCRIPTION_EFFECTIVE_FROM_IMMEDIATELY:
		return services.EffectiveFromImmediately, nil
	default:
		return services.EffectiveFromNextBillingPeriod, invalidPaymentArgument()
	}
}

func onResumeProto(value OnResume) (services.OnResume, error) {
	switch value {
	case OnResume_ON_RESUME_UNSPECIFIED,
		OnResume_ON_RESUME_START_NEW_BILLING_PERIOD:
		return services.OnResumeStartNewBillingPeriod, nil
	case OnResume_ON_RESUME_CONTINUE_EXISTING_BILLING_PERIOD:
		return services.OnResumeContinueExistingBillingPeriod, nil
	default:
		return services.OnResumeStartNewBillingPeriod, invalidPaymentArgument()
	}
}

func mutationError(err error) error {
	if errors.Is(err, paymentsvc.ErrSubscriptionLocked) {
		return connect.NewError(connect.CodeFailedPrecondition, errors.New("subscription operation not allowed"))
	}
	return apierrors.ConnectError(err)
}

func userIDFrom(ctx context.Context) (uuid.UUID, error) {
	userID, ok := authintercept.UserIDFrom(ctx)
	if !ok {
		return uuid.UUID{}, apierrors.Unauthenticated()
	}
	return userID, nil
}

func paymentEventFrom(msg *IngestEventRequest) (paymentmodels.PaymentEvent, error) {
	var event paymentmodels.PaymentEvent
	if msg.GetEventId() == "" || msg.GetEventType() == "" || !validEnvironment(msg.GetEnvironment()) ||
		msg.GetOccurredAt() == nil || len(msg.GetPayload()) == 0 {
		return event, invalidPaymentArgument()
	}
	var userID *uuid.UUID
	if msg.GetUserId() != "" {
		parsed, err := uuid.Parse(msg.GetUserId())
		if err != nil {
			return event, invalidPaymentArgument()
		}
		userID = &parsed
	}
	return paymentmodels.PaymentEvent{
		EventID:        msg.GetEventId(),
		Environment:    msg.GetEnvironment(),
		EventType:      msg.GetEventType(),
		OccurredAt:     msg.GetOccurredAt().AsTime(),
		NotificationID: nullableString(msg.GetNotificationId()),
		Source:         msg.GetSource(),
		UserID:         userID,
		CustomerID:     nullableString(msg.GetCustomerId()),
		SubscriptionID: nullableString(msg.GetSubscriptionId()),
		TransactionID:  nullableString(msg.GetTransactionId()),
		Payload:        msg.GetPayload(),
	}, nil
}

func nullableString(value string) sql.NullString {
	return sql.NullString{String: value, Valid: value != ""}
}

func validEnvironment(environment string) bool {
	return environment == "sandbox" || environment == "production"
}

func invalidPaymentArgument() error {
	return connect.NewError(connect.CodeInvalidArgument, errors.New("invalid payment request"))
}
