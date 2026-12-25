package queue

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/aws/aws-sdk-go-v2/service/sqs/types"
)

// SQSQueue receives and deletes on one queue URL.
type SQSQueue struct {
	client SQSClient
	url    string
}

func NewSQSQueue(client SQSClient, url string) *SQSQueue {
	return &SQSQueue{client: client, url: url}
}

func (q *SQSQueue) Receive(ctx context.Context, batchSize int, wait time.Duration) ([]Message, error) {
	seconds := int32(wait / time.Second)
	output, err := q.client.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
		QueueUrl:              aws.String(q.url),
		MaxNumberOfMessages:   int32(batchSize),
		WaitTimeSeconds:       seconds,
		MessageAttributeNames: []string{allMessageAttributes},
	})
	if err != nil {
		return nil, fmt.Errorf("queue: receive: %w", err)
	}
	msgs := make([]Message, 0, len(output.Messages))
	for _, raw := range output.Messages {
		attrs := make(map[string]string, len(raw.MessageAttributes))
		for name, value := range raw.MessageAttributes {
			attrs[name] = aws.ToString(value.StringValue)
		}
		msgs = append(msgs, Message{
			ID:            aws.ToString(raw.MessageId),
			ReceiptHandle: aws.ToString(raw.ReceiptHandle),
			Body:          []byte(aws.ToString(raw.Body)),
			Attributes:    attrs,
		})
	}
	return msgs, nil
}

func (q *SQSQueue) DeleteBatch(ctx context.Context, msgs []Message) error {
	if len(msgs) == 0 {
		return nil
	}
	entries := make([]types.DeleteMessageBatchRequestEntry, 0, len(msgs))
	for _, msg := range msgs {
		entries = append(entries, types.DeleteMessageBatchRequestEntry{
			Id:            aws.String(msg.ID),
			ReceiptHandle: aws.String(msg.ReceiptHandle),
		})
	}
	if _, err := q.client.DeleteMessageBatch(ctx, &sqs.DeleteMessageBatchInput{
		QueueUrl: aws.String(q.url),
		Entries:  entries,
	}); err != nil {
		return fmt.Errorf("queue: delete batch: %w", err)
	}
	return nil
}
