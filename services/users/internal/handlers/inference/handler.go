package inference

import (
	"context"
	"errors"
	"io"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/apierrors"
	authintercept "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/interceptors/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
	inferenceconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/inference/usersv1connect"
)

type InferenceHandler struct {
	inference services.InferenceService
}

var _ inferenceconnect.InferenceServiceHandler = (*InferenceHandler)(nil)

func NewInference(deps Dependencies) *InferenceHandler {
	return &InferenceHandler{inference: deps.Inference}
}

func (i *InferenceHandler) authenticated(ctx context.Context) (uuid.UUID, error) {
	if i.inference == nil {
		return uuid.Nil, apierrors.Unimplemented()
	}
	userID, ok := authintercept.UserIDFrom(ctx)
	if !ok {
		return uuid.Nil, apierrors.Unauthenticated()
	}
	return userID, nil
}

func (i *InferenceHandler) Detect(ctx context.Context, req *Request[DetectRequest]) (*Response[DetectionResult], error) {
	userID, err := i.authenticated(ctx)
	if err != nil {
		return nil, err
	}
	result, err := i.inference.Detect(ctx, userID, req.Msg)
	if err != nil {
		return nil, apierrors.Downstream(err)
	}
	return connect.NewResponse(result), nil
}

func (i *InferenceHandler) AnalyzeDocument(ctx context.Context, req *Request[AnalyzeDocumentRequest], stream *connect.ServerStream[AnalyzeDocumentEvent]) error {
	userID, err := i.authenticated(ctx)
	if err != nil {
		return err
	}
	downstream, err := i.inference.AnalyzeDocument(ctx, userID, req.Msg)
	if err != nil {
		return apierrors.Downstream(err)
	}
	defer downstream.Close()

	for {
		event, err := downstream.Recv()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return apierrors.Downstream(err)
		}
		if err := stream.Send(event); err != nil {
			return err
		}
	}
}
