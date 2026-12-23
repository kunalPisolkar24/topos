package inference

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	inferencev1 "github.com/kunalPisolkar24/detectAI/services/users/proto/inference"
)

var errNotConfigured = errors.New("inference client not configured")

func unavailable() error {
	return connect.NewError(connect.CodeUnavailable, errNotConfigured)
}

// Null is the client installed when no inference URL is configured.
type Null struct{}

func (Null) Detect(context.Context, *inferencev1.DetectRequest) (*inferencev1.DetectionResult, error) {
	return nil, unavailable()
}

func (Null) AnalyzeDocument(context.Context, *inferencev1.AnalyzeDocumentRequest) (Stream, error) {
	return nil, unavailable()
}
