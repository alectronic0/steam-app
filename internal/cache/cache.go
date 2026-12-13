// Package cache is an optional read-through cache. Without REDIS_URL nothing is stored anywhere.
package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

type Cache interface {
	Get(ctx context.Context, key string) ([]byte, bool)
	Set(ctx context.Context, key string, val []byte, ttl time.Duration)
}

type Noop struct{}

func (Noop) Get(context.Context, string) ([]byte, bool)         { return nil, false }
func (Noop) Set(context.Context, string, []byte, time.Duration) {}

type Redis struct{ client *redis.Client }

// New returns a Redis cache when url is set, otherwise Noop.
func New(url string) (Cache, error) {
	if url == "" {
		return Noop{}, nil
	}
	opts, err := redis.ParseURL(url)
	if err != nil {
		return nil, fmt.Errorf("parse REDIS_URL: %w", err)
	}
	return Redis{client: redis.NewClient(opts)}, nil
}

func (r Redis) Get(ctx context.Context, key string) ([]byte, bool) {
	val, err := r.client.Get(ctx, key).Bytes()
	if err != nil {
		return nil, false
	}
	return val, true
}

func (r Redis) Set(ctx context.Context, key string, val []byte, ttl time.Duration) {
	if err := r.client.Set(ctx, key, val, ttl).Err(); err != nil {
		log.Printf("cache set %s: %v", key, err)
	}
}

// Fetch returns the cached value for key, or calls fn and caches its result.
func Fetch[T any](ctx context.Context, c Cache, key string, ttl time.Duration, fn func() (T, error)) (T, error) {
	var out T
	if raw, ok := c.Get(ctx, key); ok {
		if err := json.Unmarshal(raw, &out); err == nil {
			return out, nil
		}
	}
	out, err := fn()
	if err != nil {
		return out, err
	}
	if raw, err := json.Marshal(out); err == nil {
		c.Set(ctx, key, raw, ttl)
	}
	return out, nil
}
