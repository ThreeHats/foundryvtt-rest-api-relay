package config

import (
	"context"
	"crypto/tls"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"
)

const (
	ClientExpiry       = 2 * time.Hour
	HeadlessSessionTTL = 3 * time.Hour
)

type RedisClient struct {
	client    *redis.Client
	connected bool
}

// NewRedisClient returns (nil, nil) when REDIS_URL is empty: Redis is optional.
// It pings the server, thus a bad URL fails at startup.
func NewRedisClient(cfg *Config) (*RedisClient, error) {
	if cfg.RedisURL == "" {
		return nil, nil
	}

	opts, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		return nil, err
	}

	// Upstash needs TLS, and its connection string does not always ask for it.
	if strings.Contains(cfg.RedisURL, "upstash.io") {
		opts.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	}

	opts.DialTimeout = 15 * time.Second
	opts.MaxRetries = 20
	opts.MinRetryBackoff = 1 * time.Second
	opts.MaxRetryBackoff = 10 * time.Second

	client := redis.NewClient(opts)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	log.Info().Msg("Redis connected")
	return &RedisClient{client: client, connected: true}, nil
}

// Client is nil when Redis is not configured.
func (r *RedisClient) Client() *redis.Client {
	if r == nil {
		return nil
	}
	return r.client
}

func (r *RedisClient) IsConnected() bool {
	return r != nil && r.connected
}

func (r *RedisClient) Close() error {
	if r == nil || r.client == nil {
		return nil
	}
	r.connected = false
	return r.client.Close()
}

// The Safe* helpers keep Redis optional: with no connection each one is a no-op
// that returns the zero value. A Redis error still reaches the caller.
func (r *RedisClient) SafeSet(ctx context.Context, key string, value any, expiration time.Duration) error {
	if !r.IsConnected() {
		return nil
	}
	return r.client.Set(ctx, key, value, expiration).Err()
}

// SafeGet reads a missing key as "", not as an error.
func (r *RedisClient) SafeGet(ctx context.Context, key string) (string, error) {
	if !r.IsConnected() {
		return "", nil
	}
	val, err := r.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", nil
	}
	return val, err
}

func (r *RedisClient) SafeDel(ctx context.Context, keys ...string) error {
	if !r.IsConnected() {
		return nil
	}
	return r.client.Del(ctx, keys...).Err()
}

func (r *RedisClient) SafeSAdd(ctx context.Context, key string, members ...any) error {
	if !r.IsConnected() {
		return nil
	}
	return r.client.SAdd(ctx, key, members...).Err()
}

func (r *RedisClient) SafeSRem(ctx context.Context, key string, members ...any) error {
	if !r.IsConnected() {
		return nil
	}
	return r.client.SRem(ctx, key, members...).Err()
}

func (r *RedisClient) SafeSMembers(ctx context.Context, key string) ([]string, error) {
	if !r.IsConnected() {
		return nil, nil
	}
	return r.client.SMembers(ctx, key).Result()
}

func (r *RedisClient) SafeSCard(ctx context.Context, key string) (int64, error) {
	if !r.IsConnected() {
		return 0, nil
	}
	return r.client.SCard(ctx, key).Result()
}

func (r *RedisClient) SafeExpire(ctx context.Context, key string, expiration time.Duration) error {
	if !r.IsConnected() {
		return nil
	}
	return r.client.Expire(ctx, key, expiration).Err()
}

// Pipeline is nil when Redis is not connected.
func (r *RedisClient) Pipeline() redis.Pipeliner {
	if !r.IsConnected() {
		return nil
	}
	return r.client.Pipeline()
}

// SafePublish carries the cross-instance disconnect broadcast, thus a revoked
// connection token also ends a WebSocket pinned to another instance.
func (r *RedisClient) SafePublish(ctx context.Context, channel string, payload any) error {
	if !r.IsConnected() {
		return nil
	}
	return r.client.Publish(ctx, channel, payload).Err()
}

// Subscribe returns nil when Redis is not connected. The caller must close the
// PubSub it returns.
func (r *RedisClient) Subscribe(ctx context.Context, channel string) *redis.PubSub {
	if !r.IsConnected() {
		return nil
	}
	return r.client.Subscribe(ctx, channel)
}

// CheckHealth reports "healthy", "unhealthy" or "disconnected".
func (r *RedisClient) CheckHealth(ctx context.Context) (string, error) {
	if !r.IsConnected() {
		return "disconnected", nil
	}
	if err := r.client.Ping(ctx).Err(); err != nil {
		return "unhealthy", err
	}
	return "healthy", nil
}
