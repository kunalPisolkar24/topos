// Package queue is the dev-plane SQS transport; Lambda receives deliveries
// through its event source mapping and never polls.
package queue

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/sqs"
)

// Queue is the dev poller's receive/delete surface.
type Queue interface {
	Receive(ctx context.Context, batchSize int, wait time.Duration) ([]Message, error)
	DeleteBatch(ctx context.Context, msgs []Message) error
}

// SQSClient is the transport interface; the SDK ships no service-wide equivalent.
type SQSClient interface {
	ReceiveMessage(ctx context.Context, params *sqs.ReceiveMessageInput, optFns ...func(*sqs.Options)) (*sqs.ReceiveMessageOutput, error)
	DeleteMessageBatch(ctx context.Context, params *sqs.DeleteMessageBatchInput, optFns ...func(*sqs.Options)) (*sqs.DeleteMessageBatchOutput, error)
}
