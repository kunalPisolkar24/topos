package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	driver "github.com/redis/go-redis/v9"

	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/util"
)

type Redis struct {
	client driver.Cmdable
}

var _ Store = (*Redis)(nil)

func NewRedis(client driver.UniversalClient) *Redis {
	return &Redis{client: client}
}

func (s *Redis) Get(ctx context.Context, key string, into any) (bool, error) {
	payload, err := s.client.Get(ctx, key).Bytes()
	if errors.Is(err, driver.Nil) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("cache: get %s: %w", key, err)
	}
	// A value that fails to decode predates the current shape; treating it as
	// a miss lets the source re-read and overwrite it.
	if err := json.Unmarshal(payload, into); err != nil {
		return false, nil
	}
	return true, nil
}

func (s *Redis) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	payload, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("cache: encode %s: %w", key, err)
	}
	if err := s.client.Set(ctx, key, payload, util.SpreadTTL(ttl, ttlJitterPercent)).Err(); err != nil {
		return fmt.Errorf("cache: set %s: %w", key, err)
	}
	return nil
}

// Delete removes keys one command at a time: a multi-key DEL must land in
// a single cluster slot, which ElastiCache Serverless rejects with
// CROSSSLOT. Single-key deletes work against every topology.
func (s *Redis) Delete(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}
	for _, key := range keys {
		if err := s.client.Del(ctx, key).Err(); err != nil {
			return fmt.Errorf("cache: delete %s: %w", key, err)
		}
	}
	return nil
}
