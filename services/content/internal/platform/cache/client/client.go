package client

import (
	"context"
	"fmt"
	"time"

	driver "github.com/redis/go-redis/v9"
)

type Client struct {
	client driver.UniversalClient
}

// PoolConfig carries the go-redis pool tuning resolved at boot. A zero
// field leaves the go-redis default (or the endpoint URL's parameter) in
// place, so a caller that sets nothing keeps pre-tuning behavior. PoolSize
// applies per cluster node, matching go-redis semantics.
type PoolConfig struct {
	PoolSize        int
	MinIdleConns    int
	PoolTimeout     time.Duration
	DialTimeout     time.Duration
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ConnMaxIdleTime time.Duration
}

// New parses the endpoint and constructs the client without dialing.
// Connectivity is established lazily by go-redis on first use and
// re-established per operation, so a constructed client recovers on its
// own when Redis returns.
//
// The scheme selects the protocol: rediss:// endpoints are ElastiCache
// Serverless, which is cluster-mode behind a single endpoint and rejects
// standalone clients with MOVED, so they get a cluster client seeded with
// that endpoint; redis:// endpoints are standalone servers (Docker) and
// keep the single-node client.
func New(endpoint string, pool PoolConfig) (*Client, error) {
	opts, err := clientOptions(endpoint, pool)
	if err != nil {
		return nil, err
	}
	if opts.TLSConfig != nil {
		return &Client{client: driver.NewClusterClient(&driver.ClusterOptions{
			Addrs:                 []string{opts.Addr},
			Username:              opts.Username,
			Password:              opts.Password,
			TLSConfig:             opts.TLSConfig,
			DialTimeout:           opts.DialTimeout,
			ReadTimeout:           opts.ReadTimeout,
			WriteTimeout:          opts.WriteTimeout,
			ContextTimeoutEnabled: opts.ContextTimeoutEnabled,
			PoolSize:              opts.PoolSize,
			PoolTimeout:           opts.PoolTimeout,
			MinIdleConns:          opts.MinIdleConns,
			ConnMaxIdleTime:       opts.ConnMaxIdleTime,
		})}, nil
	}
	return &Client{client: driver.NewClient(opts)}, nil
}

func Connect(ctx context.Context, endpoint string, pool PoolConfig) (*Client, error) {
	client, err := New(endpoint, pool)
	if err != nil {
		return nil, err
	}
	if err := client.Ping(ctx); err != nil {
		_ = client.Disconnect(ctx)
		return nil, fmt.Errorf("redis: ping: %w", err)
	}
	return client, nil
}

// clientOptions builds the driver's options for an endpoint. The context
// timeout is enabled because the driver otherwise ignores the caller's
// deadline and waits out the socket timeout, holding a caller for seconds
// while the server stalls.
func clientOptions(endpoint string, pool PoolConfig) (*driver.Options, error) {
	opts, err := driver.ParseURL(endpoint)
	if err != nil {
		return nil, fmt.Errorf("redis: parse endpoint: %w", err)
	}
	applyPoolConfig(opts, pool)
	opts.ContextTimeoutEnabled = true
	return opts, nil
}

// applyPoolConfig writes every positive tuning field onto the parsed
// options, after ParseURL so boot-resolved values win over endpoint URL
// parameters. Zero fields are left untouched.
func applyPoolConfig(opts *driver.Options, pool PoolConfig) {
	if pool.PoolSize > 0 {
		opts.PoolSize = pool.PoolSize
	}
	if pool.MinIdleConns > 0 {
		opts.MinIdleConns = pool.MinIdleConns
	}
	if pool.PoolTimeout > 0 {
		opts.PoolTimeout = pool.PoolTimeout
	}
	if pool.DialTimeout > 0 {
		opts.DialTimeout = pool.DialTimeout
	}
	if pool.ReadTimeout > 0 {
		opts.ReadTimeout = pool.ReadTimeout
	}
	if pool.WriteTimeout > 0 {
		opts.WriteTimeout = pool.WriteTimeout
	}
	if pool.ConnMaxIdleTime > 0 {
		opts.ConnMaxIdleTime = pool.ConnMaxIdleTime
	}
}

func (c *Client) Raw() driver.UniversalClient {
	return c.client
}

func (c *Client) Ping(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}

func (c *Client) Disconnect(context.Context) error {
	return c.client.Close()
}
