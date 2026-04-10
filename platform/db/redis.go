package db

import (
	"context"
	"fmt"

	"github.com/koer/koer-module/pkg/config"
	"github.com/koer/koer-module/pkg/connection"
	"github.com/redis/go-redis/v9"
)

// Redis wraps the shared-module Redis client with service-level lifecycle helpers.
type Redis struct {
	Client *redis.Client
}

// NewRedis creates a new Redis connection using the shared-module adapter.
func NewRedis(cfg config.RedisConfig) *Redis {
	return &Redis{
		Client: connection.NewRedisClient(cfg),
	}
}

// Ping verifies the connection is alive.
func (r *Redis) Ping(ctx context.Context) error {
	if err := r.Client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("platform/db: redis ping: %w", err)
	}
	return nil
}

// Close gracefully shuts down the connection.
func (r *Redis) Close() error {
	return r.Client.Close()
}
