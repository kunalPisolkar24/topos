// Package contracts holds the vocabulary every queue consumer shares.
package contracts

import "context"

// Consumer handles one queue's messages by calling its own downstream service.
type Consumer interface {
	Name() string
	Handle(ctx context.Context, msg Message) error
}
