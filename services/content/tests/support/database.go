package testsupport

import (
	"context"

	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/db"
)

type FakeDatabase struct {
	PingErr error
}

var _ db.Database = FakeDatabase{}

func (f FakeDatabase) Ping(context.Context) error       { return f.PingErr }
func (f FakeDatabase) Disconnect(context.Context) error { return nil }
