package queue

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const JobQueueKey = "automation:jobs:pending"

// Client wraps the redis.Client to abstract queue operations.
type Client struct {
	client *redis.Client
}

// Connect establishes a connection to Redis.
func Connect(ctx context.Context, redisURL string) (*Client, error) {
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("parsing redis URL: %w", err)
	}

	// Minimal configuration for resilience
	opts.DialTimeout = 5 * time.Second
	opts.ReadTimeout = 3 * time.Second
	opts.WriteTimeout = 3 * time.Second

	client := redis.NewClient(opts)

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("pinging redis: %w", err)
	}

	return &Client{
		client: client,
	}, nil
}

// Push enqueues a run ID at the tail of the job queue.
func (c *Client) Push(ctx context.Context, runID string) error {
	if err := c.client.RPush(ctx, JobQueueKey, runID).Err(); err != nil {
		return fmt.Errorf("pushing to queue: %w", err)
	}
	return nil
}

// Pop blocks until a run ID is available and returns it.
// timeout controls how long to block — 0 blocks forever.
func (c *Client) Pop(ctx context.Context, timeout time.Duration) (string, error) {
	result, err := c.client.BLPop(ctx, timeout, JobQueueKey).Result()
	if err == redis.Nil {
		return "", nil // timeout expired, no item
	}
	if err != nil {
		return "", fmt.Errorf("popping from queue: %w", err)
	}
	// BLPop returns [key, value]
	return result[1], nil
}

// PublishLog sends a log line to a specific run's channel
func (c *Client) PublishLog(ctx context.Context, runID, logLine string) error {
	channel := fmt.Sprintf("logs:%s", runID)
	if err := c.client.Publish(ctx, channel, logLine).Err(); err != nil {
		return fmt.Errorf("publishing log: %w", err)
	}
	return nil
}

// SubscribeLogs returns a PubSub instance subscribed to a specific run's logs.
// The caller is responsible for calling Close() on the returned *redis.PubSub.
func (c *Client) SubscribeLogs(ctx context.Context, runID string) *redis.PubSub {
	channel := fmt.Sprintf("logs:%s", runID)
	return c.client.Subscribe(ctx, channel)
}
