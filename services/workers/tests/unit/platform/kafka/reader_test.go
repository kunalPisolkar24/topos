package kafka_test

import (
	"context"
	"testing"

	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/kafka"
)

func TestReaderFetcherCancelledContext(t *testing.T) {
	fetcher := kafka.NewReaderFetcher(kafka.ReaderDependencies{
		Brokers: []string{"localhost:1"},
		GroupID: "workers",
		Topic:   "posts",
	})
	defer func() {
		if err := fetcher.Close(); err != nil {
			t.Fatalf("close: %v", err)
		}
	}()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := fetcher.Fetch(ctx); err == nil {
		t.Fatal("fetch on a cancelled context must fail")
	}
	msg := kafka.Message{Topic: "posts", Partition: 0, Offset: 1}
	if err := fetcher.Commit(ctx, msg); err == nil {
		t.Fatal("commit on a cancelled context must fail")
	}
}
