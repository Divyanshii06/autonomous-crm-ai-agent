package database

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

// InitRedis initializes a Redis connection
func InitRedis() (*redis.Client, error) {
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}

	redisPassword := os.Getenv("REDIS_PASSWORD")
	redisDB := 0

	client := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: redisPassword,
		DB:       redisDB,
	})

	// Test the connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		log.Printf("Error pinging Redis: %v", err)
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	log.Printf("Redis connected successfully to %s", redisAddr)
	return client, nil
}

// CacheSet stores a value in Redis with an optional expiration
func CacheSet(client *redis.Client, key string, value interface{}, ttl time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Set(ctx, key, value, ttl).Err(); err != nil {
		log.Printf("Error setting Redis key %s: %v", key, err)
		return fmt.Errorf("failed to set cache key: %w", err)
	}

	return nil
}

// CacheGet retrieves a value from Redis
func CacheGet(client *redis.Client, key string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	val, err := client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return "", nil // Key does not exist
		}
		log.Printf("Error getting Redis key %s: %v", key, err)
		return "", fmt.Errorf("failed to get cache key: %w", err)
	}

	return val, nil
}

// CacheDel deletes a key from Redis
func CacheDel(client *redis.Client, key string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Del(ctx, key).Err(); err != nil {
		log.Printf("Error deleting Redis key %s: %v", key, err)
		return fmt.Errorf("failed to delete cache key: %w", err)
	}

	return nil
}

// CachePush pushes an element to a Redis list
func CachePush(client *redis.Client, key string, values ...interface{}) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.RPush(ctx, key, values...).Err(); err != nil {
		log.Printf("Error pushing to Redis list %s: %v", key, err)
		return fmt.Errorf("failed to push to cache list: %w", err)
	}

	return nil
}

// CacheRange retrieves a range from a Redis list
func CacheRange(client *redis.Client, key string, start, stop int64) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	vals, err := client.LRange(ctx, key, start, stop).Result()
	if err != nil {
		log.Printf("Error retrieving Redis list %s: %v", key, err)
		return nil, fmt.Errorf("failed to get cache range: %w", err)
	}

	return vals, nil
}

// Close closes the Redis connection
func CloseRedis(client *redis.Client) error {
	return client.Close()
}
