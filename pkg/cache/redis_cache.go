package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"smartsure/pkg/logger"

	"github.com/go-redis/redis/v8"
)

// RedisCache provides Redis-based caching functionality
type RedisCache struct {
	client *redis.Client
	logger *logger.Logger
	prefix string
}

// CacheConfig holds Redis cache configuration
type CacheConfig struct {
	Address    string
	Password   string
	DB         int
	MaxRetries int
	PoolSize   int
	KeyPrefix  string
	DefaultTTL time.Duration
}

// NewRedisCache creates a new Redis cache instance
func NewRedisCache(config CacheConfig, logger *logger.Logger) (*RedisCache, error) {
	client := redis.NewClient(&redis.Options{
		Addr:       config.Address,
		Password:   config.Password,
		DB:         config.DB,
		MaxRetries: config.MaxRetries,
		PoolSize:   config.PoolSize,
	})

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	logger.Info("Redis cache connected successfully",
		"address", config.Address,
		"db", config.DB,
		"prefix", config.KeyPrefix)

	return &RedisCache{
		client: client,
		logger: logger,
		prefix: config.KeyPrefix,
	}, nil
}

// key generates a prefixed cache key
func (c *RedisCache) key(key string) string {
	return fmt.Sprintf("%s:%s", c.prefix, key)
}

// Set stores a value in cache with TTL
func (c *RedisCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal cache value: %w", err)
	}

	err = c.client.Set(ctx, c.key(key), data, ttl).Err()
	if err != nil {
		c.logger.Error("Failed to set cache value", "key", key, "error", err)
		return fmt.Errorf("failed to set cache value: %w", err)
	}

	c.logger.Debug("Cache value set", "key", key, "ttl", ttl)
	return nil
}

// Get retrieves a value from cache
func (c *RedisCache) Get(ctx context.Context, key string, dest interface{}) error {
	data, err := c.client.Get(ctx, c.key(key)).Result()
	if err != nil {
		if err == redis.Nil {
			return ErrCacheMiss
		}
		c.logger.Error("Failed to get cache value", "key", key, "error", err)
		return fmt.Errorf("failed to get cache value: %w", err)
	}

	err = json.Unmarshal([]byte(data), dest)
	if err != nil {
		c.logger.Error("Failed to unmarshal cache value", "key", key, "error", err)
		return fmt.Errorf("failed to unmarshal cache value: %w", err)
	}

	c.logger.Debug("Cache hit", "key", key)
	return nil
}

// Delete removes a value from cache
func (c *RedisCache) Delete(ctx context.Context, key string) error {
	err := c.client.Del(ctx, c.key(key)).Err()
	if err != nil {
		c.logger.Error("Failed to delete cache value", "key", key, "error", err)
		return fmt.Errorf("failed to delete cache value: %w", err)
	}

	c.logger.Debug("Cache value deleted", "key", key)
	return nil
}

// DeletePattern removes all keys matching a pattern
func (c *RedisCache) DeletePattern(ctx context.Context, pattern string) error {
	keys, err := c.client.Keys(ctx, c.key(pattern)).Result()
	if err != nil {
		return fmt.Errorf("failed to get keys for pattern: %w", err)
	}

	if len(keys) == 0 {
		return nil
	}

	err = c.client.Del(ctx, keys...).Err()
	if err != nil {
		c.logger.Error("Failed to delete cache pattern", "pattern", pattern, "error", err)
		return fmt.Errorf("failed to delete cache pattern: %w", err)
	}

	c.logger.Info("Cache pattern deleted", "pattern", pattern, "keys_deleted", len(keys))
	return nil
}

// Exists checks if a key exists in cache
func (c *RedisCache) Exists(ctx context.Context, key string) (bool, error) {
	count, err := c.client.Exists(ctx, c.key(key)).Result()
	if err != nil {
		return false, fmt.Errorf("failed to check cache existence: %w", err)
	}
	return count > 0, nil
}

// SetNX sets a value only if the key doesn't exist (atomic operation)
func (c *RedisCache) SetNX(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return false, fmt.Errorf("failed to marshal cache value: %w", err)
	}

	result, err := c.client.SetNX(ctx, c.key(key), data, ttl).Result()
	if err != nil {
		c.logger.Error("Failed to set cache value NX", "key", key, "error", err)
		return false, fmt.Errorf("failed to set cache value NX: %w", err)
	}

	if result {
		c.logger.Debug("Cache value set NX", "key", key, "ttl", ttl)
	}
	return result, nil
}

// Increment atomically increments a counter
func (c *RedisCache) Increment(ctx context.Context, key string, delta int64) (int64, error) {
	result, err := c.client.IncrBy(ctx, c.key(key), delta).Result()
	if err != nil {
		c.logger.Error("Failed to increment cache counter", "key", key, "error", err)
		return 0, fmt.Errorf("failed to increment cache counter: %w", err)
	}

	c.logger.Debug("Cache counter incremented", "key", key, "delta", delta, "result", result)
	return result, nil
}

// SetWithExpire sets a value with expiration time
func (c *RedisCache) SetWithExpire(ctx context.Context, key string, value interface{}, expireAt time.Time) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal cache value: %w", err)
	}

	err = c.client.Set(ctx, c.key(key), data, 0).Err()
	if err != nil {
		return fmt.Errorf("failed to set cache value: %w", err)
	}

	err = c.client.ExpireAt(ctx, c.key(key), expireAt).Err()
	if err != nil {
		c.logger.Error("Failed to set cache expiration", "key", key, "error", err)
		return fmt.Errorf("failed to set cache expiration: %w", err)
	}

	c.logger.Debug("Cache value set with expiration", "key", key, "expire_at", expireAt)
	return nil
}

// GetTTL returns the remaining time to live for a key
func (c *RedisCache) GetTTL(ctx context.Context, key string) (time.Duration, error) {
	ttl, err := c.client.TTL(ctx, c.key(key)).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to get TTL: %w", err)
	}
	return ttl, nil
}

// Close closes the Redis connection
func (c *RedisCache) Close() error {
	return c.client.Close()
}

// Health checks Redis connection health
func (c *RedisCache) Health(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}

// GetStats returns Redis connection statistics
func (c *RedisCache) GetStats() *redis.PoolStats {
	return c.client.PoolStats()
}

// Cache errors
var (
	ErrCacheMiss = fmt.Errorf("cache miss")
)
