package inference

import (
	"io"

	"connectrpc.com/connect"

	inferencev1 "github.com/kunalPisolkar24/detectAI/services/users/proto/inference"
)

type streamAdapter struct {
	inner *connect.ServerStreamForClient[inferencev1.AnalyzeDocumentEvent]
}

func (s *streamAdapter) Recv() (*inferencev1.AnalyzeDocumentEvent, error) {
	if s.inner.Receive() {
		return s.inner.Msg(), nil
	}
	if err := s.inner.Err(); err != nil {
		return nil, err
	}
	return nil, io.EOF
}

func (s *streamAdapter) Close() error { return s.inner.Close() }
