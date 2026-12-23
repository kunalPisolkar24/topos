// Package inference holds the use cases for the inference facade:
// authenticated, usage-gated pass-throughs to the inference service.
package inference

import (
	"context"

	"github.com/google/uuid"

	inferenceclient "github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/inference"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
	inferencev1 "github.com/kunalPisolkar24/detectAI/services/users/proto/inference"
)

type Service struct {
	client inferenceclient.Client
	gate   UsageGate
}

func NewService(deps Dependencies) *Service {
	return &Service{client: deps.Client, gate: deps.Gate}
}

var _ services.InferenceService = (*Service)(nil)

func (s *Service) Detect(ctx context.Context, userID uuid.UUID, req *inferencev1.DetectRequest) (*inferencev1.DetectionResult, error) {
	if s.gate != nil {
		if err := s.gate.Check(ctx, userID); err != nil {
			return nil, err
		}
	}
	result, err := s.client.Detect(ctx, req)
	if err != nil {
		return nil, err
	}
	if s.gate != nil {
		s.gate.Charge(ctx, userID)
	}
	return result, nil
}

func (s *Service) AnalyzeDocument(ctx context.Context, userID uuid.UUID, req *inferencev1.AnalyzeDocumentRequest) (inferenceclient.Stream, error) {
	if s.gate != nil {
		if err := s.gate.Check(ctx, userID); err != nil {
			return nil, err
		}
	}
	stream, err := s.client.AnalyzeDocument(ctx, req)
	if err != nil {
		return nil, err
	}
	if s.gate == nil {
		return stream, nil
	}
	return &usageStream{
		inner: stream,
		charge: func() {
			s.gate.Charge(ctx, userID)
		},
	}, nil
}

// usageStream charges exactly once, when the result event arrives and
// before it is handed upstream.
type usageStream struct {
	inner   inferenceclient.Stream
	charge  func()
	charged bool
}

func (s *usageStream) Recv() (*inferencev1.AnalyzeDocumentEvent, error) {
	event, err := s.inner.Recv()
	if err == nil && !s.charged && event.GetResult() != nil {
		s.charged = true
		s.charge()
	}
	return event, err
}

func (s *usageStream) Close() error { return s.inner.Close() }
