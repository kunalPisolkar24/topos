package payments

import (
	"context"

	"connectrpc.com/connect"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/apierrors"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
	paymentsconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/payments/usersv1connect"
)

type WorkerHandler struct {
	payments services.PaymentService
}

var _ paymentsconnect.PaymentWorkerServiceHandler = (*WorkerHandler)(nil)

func NewWorker(deps Dependencies) *WorkerHandler {
	return &WorkerHandler{payments: deps.Payments}
}

func (w *WorkerHandler) IngestEvent(ctx context.Context, req *Request[IngestEventRequest]) (*Response[IngestEventResponse], error) {
	if w.payments == nil {
		return nil, apierrors.Unimplemented()
	}
	event, err := paymentEventFrom(req.Msg)
	if err != nil {
		return nil, err
	}
	inserted, err := w.payments.IngestEvent(ctx, event)
	if err != nil {
		return nil, apierrors.ConnectError(err)
	}
	return connect.NewResponse(&IngestEventResponse{Inserted: inserted}), nil
}

func (w *WorkerHandler) ProcessBatch(ctx context.Context, req *Request[ProcessBatchRequest]) (*Response[ProcessBatchResponse], error) {
	if w.payments == nil {
		return nil, apierrors.Unimplemented()
	}
	result, err := w.payments.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: int(req.Msg.GetBatchLimit()), Lease: req.Msg.GetLease().AsDuration()})
	if err != nil {
		return nil, apierrors.ConnectError(err)
	}
	return connect.NewResponse(&ProcessBatchResponse{
		Applied:  int32(result.Applied),
		Stale:    int32(result.Stale),
		Ignored:  int32(result.Ignored),
		Retried:  int32(result.Retried),
		Orphaned: int32(result.Orphaned),
	}), nil
}

func (w *WorkerHandler) Sweep(ctx context.Context, req *Request[PaymentSweepRequest]) (*Response[PaymentSweepResponse], error) {
	if w.payments == nil {
		return nil, apierrors.Unimplemented()
	}
	environment := req.Msg.GetEnvironment()
	if !validEnvironment(environment) || req.Msg.GetSweepTime() == nil {
		return nil, invalidPaymentArgument()
	}
	canceled, err := w.payments.Sweep(ctx, services.SweepInput{Environment: environment, BatchLimit: int(req.Msg.GetBatchLimit()), SweepTime: req.Msg.GetSweepTime().AsTime()})
	if err != nil {
		return nil, apierrors.ConnectError(err)
	}
	return connect.NewResponse(&PaymentSweepResponse{Canceled: int32(canceled)}), nil
}

func (w *WorkerHandler) Cleanup(ctx context.Context, req *Request[PaymentCleanupRequest]) (*Response[PaymentCleanupResponse], error) {
	if w.payments == nil {
		return nil, apierrors.Unimplemented()
	}
	deleted, err := w.payments.Cleanup(ctx, services.CleanupInput{OlderThan: req.Msg.GetOlderThan().AsDuration(), BatchLimit: int(req.Msg.GetBatchLimit())})
	if err != nil {
		return nil, apierrors.ConnectError(err)
	}
	return connect.NewResponse(&PaymentCleanupResponse{Deleted: int32(deleted)}), nil
}
