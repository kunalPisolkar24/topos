// Package inference is the outbound client for the inference service,
// spoken to over HTTP/2 with the native gRPC protocol.
package inference

import (
	"context"

	inferencev1 "github.com/kunalPisolkar24/detectAI/services/users/proto/inference"
)

type Client interface {
	Detect(ctx context.Context, req *inferencev1.DetectRequest) (*inferencev1.DetectionResult, error)
	AnalyzeDocument(ctx context.Context, req *inferencev1.AnalyzeDocumentRequest) (Stream, error)
}

type Stream interface {
	Recv() (*inferencev1.AnalyzeDocumentEvent, error)
	Close() error
}
