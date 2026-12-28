package contracts

import "context"

type Consumer interface {
	Name() string
	Handle(ctx context.Context, msg Message) error
}
