package db_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/kunalPisolkar24/topos/services/content/internal/platform/db"
	"github.com/kunalPisolkar24/topos/services/content/tests/integration/support"
)

const testDatabase = "content_db_test"

func TestMain(m *testing.M) {
	support.Main(m)
}

func TestConnectPingsAndDisconnects(t *testing.T) {
	client := connectContainer(t)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Ping(ctx); err != nil {
		t.Fatalf("Ping: %v", err)
	}
	if err := client.Disconnect(ctx); err != nil {
		t.Fatalf("Disconnect: %v", err)
	}
}

func TestConnectFailsLoudOnUnreachable(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	client, err := db.Connect(ctx, "mongodb://127.0.0.1:1", testDatabase, db.PoolConfig{})
	if err == nil {
		_ = client.Disconnect(context.Background())
		t.Fatal("Connect = nil error, want a failure against a closed port")
	}
}

func TestWithTransactionCommitsAndRollsBack(t *testing.T) {
	client := connectContainer(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	collection := client.Database().Collection("tx_probe")
	if err := collection.Drop(ctx); err != nil {
		t.Fatalf("Drop: %v", err)
	}
	t.Cleanup(func() { _ = collection.Drop(context.Background()) })

	err := client.WithTransaction(ctx, func(txCtx context.Context) error {
		_, err := collection.InsertOne(txCtx, bson.M{"_id": "committed"})
		return err
	})
	if err != nil {
		t.Fatalf("WithTransaction(commit): %v", err)
	}

	boom := errors.New("boom")
	err = client.WithTransaction(ctx, func(txCtx context.Context) error {
		if _, err := collection.InsertOne(txCtx, bson.M{"_id": "aborted"}); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("WithTransaction(rollback) err = %v, want the callback error", err)
	}

	var committed bson.M
	if err := collection.FindOne(ctx, bson.M{"_id": "committed"}).Decode(&committed); err != nil {
		t.Fatalf("committed document missing: %v", err)
	}
	var aborted bson.M
	if err := collection.FindOne(ctx, bson.M{"_id": "aborted"}).Decode(&aborted); err == nil {
		t.Fatal("aborted document present, want the transaction rolled back")
	}
}

func connectContainer(t *testing.T) *db.Client {
	t.Helper()
	uri := support.Mongo(t).URI
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	client, err := db.Connect(ctx, uri, testDatabase, db.PoolConfig{})
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	t.Cleanup(func() {
		disCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = client.Disconnect(disCtx)
	})
	return client
}
