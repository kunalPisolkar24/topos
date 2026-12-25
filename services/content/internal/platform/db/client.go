package db

import (
	"context"
	"fmt"
	"time"

	driver "go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Client struct {
	client   *driver.Client
	database *driver.Database
}

var _ Database = (*Client)(nil)
var _ Transactor = (*Client)(nil)

// PoolConfig carries the mongo pool tuning resolved at boot. A zero field
// leaves the driver default (or the URI's option) in place, so a caller
// that sets nothing keeps pre-tuning behavior.
type PoolConfig struct {
	MaxPoolSize            uint64
	MinPoolSize            uint64
	MaxConnIdleTime        time.Duration
	ConnectTimeout         time.Duration
	ServerSelectionTimeout time.Duration
}

func Connect(ctx context.Context, uri, database string, pool PoolConfig) (*Client, error) {
	opts := options.Client().ApplyURI(uri)
	applyPoolConfig(opts, pool)
	client, err := driver.Connect(opts)
	if err != nil {
		return nil, fmt.Errorf("mongo: connect: %w", err)
	}
	if err := client.Ping(ctx, nil); err != nil {
		_ = client.Disconnect(ctx)
		return nil, fmt.Errorf("mongo: ping: %w", err)
	}
	return &Client{client: client, database: client.Database(database)}, nil
}

// applyPoolConfig writes every positive tuning field onto the options,
// after ApplyURI so boot-resolved values win over URI parameters. Zero
// fields are left untouched.
func applyPoolConfig(opts *options.ClientOptions, pool PoolConfig) {
	if pool.MaxPoolSize > 0 {
		opts.SetMaxPoolSize(pool.MaxPoolSize)
	}
	if pool.MinPoolSize > 0 {
		opts.SetMinPoolSize(pool.MinPoolSize)
	}
	if pool.MaxConnIdleTime > 0 {
		opts.SetMaxConnIdleTime(pool.MaxConnIdleTime)
	}
	if pool.ConnectTimeout > 0 {
		opts.SetConnectTimeout(pool.ConnectTimeout)
	}
	if pool.ServerSelectionTimeout > 0 {
		opts.SetServerSelectionTimeout(pool.ServerSelectionTimeout)
	}
}

// ConnectWithRetry dials until the server answers or the caller's budget runs
// out. It absorbs the race where the process starts before mongo is ready, and
// returns the last failure so a wrong URI is still reported at boot.
func ConnectWithRetry(ctx context.Context, uri, database string, pool PoolConfig, interval time.Duration) (*Client, error) {
	for {
		client, err := Connect(ctx, uri, database, pool)
		if err == nil {
			return client, nil
		}
		if ctx.Err() != nil {
			return nil, err
		}
		select {
		case <-ctx.Done():
			return nil, err
		case <-time.After(interval):
		}
	}
}

func (c *Client) Database() *driver.Database {
	return c.database
}

func (c *Client) Ping(ctx context.Context) error {
	return c.client.Ping(ctx, nil)
}

func (c *Client) Disconnect(ctx context.Context) error {
	return c.client.Disconnect(ctx)
}

// WithTransaction runs fn inside a multi-document transaction on a
// fresh session and commits when fn returns nil. Returning an error
// aborts, rolling back every write composed on the session context
// fn receives. Requires a replica-set member or mongos.
func (c *Client) WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	session, err := c.client.StartSession()
	if err != nil {
		return fmt.Errorf("mongo: start session: %w", err)
	}
	defer session.EndSession(ctx)

	_, err = session.WithTransaction(ctx, func(sessCtx context.Context) (any, error) {
		return nil, fn(sessCtx)
	})
	if err != nil {
		return fmt.Errorf("mongo: transaction: %w", err)
	}
	return nil
}
