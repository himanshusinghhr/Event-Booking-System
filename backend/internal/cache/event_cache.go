package cache

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

const cacheTTL = 30 * time.Second

// EventCache caches event remaining capacity in Redis to avoid hitting PostgreSQL on every read.
type EventCache struct {
	client *redis.Client
}

func newEventCache(client *redis.Client) *EventCache {
	return &EventCache{client: client}
}

// GetRemaining returns the cached remaining capacity for an event.
// Returns (value, true) on hit, (0, false) on miss.
func (c *EventCache) GetRemaining(ctx context.Context, eventID string) (int, bool) {
	val, err := c.client.Get(ctx, cacheKey(eventID)).Result()
	if err != nil {
		return 0, false
	}
	n, err := strconv.Atoi(val)
	if err != nil {
		return 0, false
	}
	return n, true
}

// SetRemaining caches the remaining capacity with a 30-second TTL.
func (c *EventCache) SetRemaining(ctx context.Context, eventID string, remaining int) {
	c.client.Set(ctx, cacheKey(eventID), strconv.Itoa(remaining), cacheTTL)
}

// Invalidate removes the cached capacity so the next read goes to PostgreSQL.
func (c *EventCache) Invalidate(ctx context.Context, eventID string) {
	c.client.Del(ctx, cacheKey(eventID))
}

func cacheKey(eventID string) string {
	return fmt.Sprintf("cache:event:%s:remaining", eventID)
}
