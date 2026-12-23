package inference

import (
	"connectrpc.com/connect"
	inferencev1 "github.com/kunalPisolkar24/detectAI/services/users/proto/inference"
)

type (
	Request[T any]         = connect.Request[T]
	Response[T any]        = connect.Response[T]
	AnalyzeDocumentEvent   = inferencev1.AnalyzeDocumentEvent
	AnalyzeDocumentRequest = inferencev1.AnalyzeDocumentRequest
	DetectRequest          = inferencev1.DetectRequest
	DetectionResult        = inferencev1.DetectionResult
)
