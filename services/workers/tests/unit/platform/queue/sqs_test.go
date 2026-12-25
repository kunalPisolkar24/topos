package queue_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/aws/aws-sdk-go-v2/service/sqs/types"

	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/queue"
)

type fakeSQSClient struct {
	receiveOut *sqs.ReceiveMessageOutput
	receiveErr error
	deleteErr  error
	gotReceive *sqs.ReceiveMessageInput
	gotDelete  *sqs.DeleteMessageBatchInput
}

func (f *fakeSQSClient) ReceiveMessage(_ context.Context, in *sqs.ReceiveMessageInput, _ ...func(*sqs.Options)) (*sqs.ReceiveMessageOutput, error) {
	f.gotReceive = in
	if f.receiveErr != nil {
		return nil, f.receiveErr
	}
	return f.receiveOut, nil
}

func (f *fakeSQSClient) DeleteMessageBatch(_ context.Context, in *sqs.DeleteMessageBatchInput, _ ...func(*sqs.Options)) (*sqs.DeleteMessageBatchOutput, error) {
	f.gotDelete = in
	if f.deleteErr != nil {
		return nil, f.deleteErr
	}
	return &sqs.DeleteMessageBatchOutput{}, nil
}

func TestSQSQueueReceiveMapsMessages(t *testing.T) {
	client := &fakeSQSClient{receiveOut: &sqs.ReceiveMessageOutput{Messages: []types.Message{{
		MessageId: aws.String("m1"), ReceiptHandle: aws.String("r1"), Body: aws.String(`{}`),
		MessageAttributes: map[string]types.MessageAttributeValue{
			"event_id": {StringValue: aws.String("evt_1")},
		},
	}}}}
	q := queue.NewSQSQueue(client, "http://localhost:9324/000000000000/payment_events.fifo")
	msgs, err := q.Receive(context.Background(), 5, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 1 || msgs[0].ID != "m1" || msgs[0].ReceiptHandle != "r1" || msgs[0].Attributes["event_id"] != "evt_1" {
		t.Fatalf("messages = %+v", msgs)
	}
	if client.gotReceive == nil || aws.ToString(client.gotReceive.QueueUrl) == "" ||
		client.gotReceive.MaxNumberOfMessages != 5 || client.gotReceive.WaitTimeSeconds != 3 {
		t.Fatalf("receive input = %+v", client.gotReceive)
	}
}

func TestSQSQueueReceiveErrorAndDelete(t *testing.T) {
	client := &fakeSQSClient{receiveErr: errors.New("down")}
	q := queue.NewSQSQueue(client, "http://localhost:9324/q.fifo")
	if _, err := q.Receive(context.Background(), 1, time.Second); err == nil {
		t.Fatal("receive error must propagate")
	}

	client.receiveErr = nil
	if err := q.DeleteBatch(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if client.gotDelete != nil {
		t.Fatal("empty delete must not call the client")
	}
	if err := q.DeleteBatch(context.Background(), []queue.Message{{ID: "m1", ReceiptHandle: "r1"}}); err != nil {
		t.Fatal(err)
	}
	if client.gotDelete == nil || len(client.gotDelete.Entries) != 1 ||
		aws.ToString(client.gotDelete.Entries[0].ReceiptHandle) != "r1" {
		t.Fatalf("delete input = %+v", client.gotDelete)
	}
	client.deleteErr = errors.New("down")
	if err := q.DeleteBatch(context.Background(), []queue.Message{{ID: "m1", ReceiptHandle: "r1"}}); err == nil {
		t.Fatal("delete error must propagate")
	}
}
