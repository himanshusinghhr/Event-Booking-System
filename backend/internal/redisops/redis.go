package redisops

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type Redis struct {
	client *redis.Client

	holdScriptSHA    string
	releaseScriptSHA string
}

func NewRedis(ctx context.Context, addr string) (*Redis, error) {
	client := redis.NewClient(&redis.Options{
		Addr: addr,
	})

	// Load Lua scripts once for stable SHA.
	r := &Redis{client: client}
	var err error
	r.holdScriptSHA, err = client.ScriptLoad(ctx, holdLua).Result()
	if err != nil {
		return nil, err
	}
	r.releaseScriptSHA, err = client.ScriptLoad(ctx, releaseLua).Result()
	if err != nil {
		return nil, err
	}

	return r, nil
}

func SyncRedisCapacityFromDB(ctx context.Context, pool *pgxpool.Pool, r *Redis, _ time.Duration) error {
	// Recreate “remaining capacity” counters from DB booked_count.
	rows, err := pool.Query(ctx, `SELECT id, capacity, booked_count FROM events`)
	if err != nil {
		return err
	}
	defer rows.Close()

	pipe := r.client.Pipeline()
	for rows.Next() {
		var id string
		var capacity int
		var booked int
		if err := rows.Scan(&id, &capacity, &booked); err != nil {
			return err
		}
		remaining := capacity - booked
		if remaining < 0 {
			remaining = 0
		}
		key := eventAvailableKey(id)
		pipe.Set(ctx, key, remaining, 0)
	}
	_, err = pipe.Exec(ctx)
	return err
}

func (r *Redis) GetInt(ctx context.Context, key string) (int, error) {
	val, err := r.client.Get(ctx, key).Result()
	if err != nil {
		return 0, err
	}
	// go-redis returns as string; parse using redis itself by INCRBY +0? avoid extra parsing?
	// For small take-home simplicity, parse locally.
	i, err := parseInt(val)
	if err != nil {
		return 0, err
	}
	return i, nil
}

func parseInt(s string) (int, error) {
	var i int
	_, err := fmt.Sscanf(s, "%d", &i)
	return i, err
}

func (r *Redis) HoldSpot(ctx context.Context, eventID string, bookingID string, userID string, ttl time.Duration) (bool, error) {
	availableKey := eventAvailableKey(eventID)
	holdKey := holdBookingKey(eventID, bookingID)

	ttlMs := int64(ttl / time.Millisecond)

	// Lua returns {successInt, remainingInt}
	res, err := r.client.EvalSha(ctx, r.holdScriptSHA,
		[]string{availableKey, holdKey},
		userID,
		ttlMs,
	).Result()
	if err != nil {
		return false, err
	}

	arr, ok := res.([]any)
	if !ok || len(arr) == 0 {
		return false, fmt.Errorf("unexpected lua result: %T", res)
	}
	successInt, _ := arr[0].(int64)
	return successInt == 1, nil
}

func (r *Redis) ReleaseSpot(ctx context.Context, eventID string, bookingID string) (bool, error) {
	availableKey := eventAvailableKey(eventID)
	holdKey := holdBookingKey(eventID, bookingID)
	releaseMarkerKey := releaseMarkerKey(eventID, bookingID)

	// Lua returns {releasedInt, newAvailableInt}
	res, err := r.client.EvalSha(ctx, r.releaseScriptSHA,
		[]string{availableKey, releaseMarkerKey, holdKey},
		markerTTLMillis(),
	).Result()
	if err != nil {
		return false, err
	}

	arr, ok := res.([]any)
	if !ok || len(arr) == 0 {
		return false, fmt.Errorf("unexpected lua result: %T", res)
	}
	releasedInt, _ := arr[0].(int64)
	return releasedInt == 1, nil
}

func eventAvailableKey(eventID string) string {
	return fmt.Sprintf("event:%s:available", eventID)
}

func holdBookingKey(eventID string, bookingID string) string {
	return fmt.Sprintf("hold:event:%s:booking:%s", eventID, bookingID)
}

func releaseMarkerKey(eventID string, bookingID string) string {
	return fmt.Sprintf("released:event:%s:booking:%s", eventID, bookingID)
}

func markerTTLMillis() int64 {
	// Marker prevents double-increment if release is retried after Redis key expiry.
	// 24h is plenty for a demo/assignment.
	return int64((24 * time.Hour) / time.Millisecond)
}

// If available > 0: decrement by 1, create hold key with TTL, return success.
// Otherwise: return 0.
const holdLua = `
local available = tonumber(redis.call('GET', KEYS[1]) or '0')
if available <= 0 then
  return {0, available}
end
redis.call('DECR', KEYS[1])
redis.call('SET', KEYS[2], ARGV[1], 'PX', ARGV[2])
return {1, available - 1}
`

// Idempotent release using a “marker key” to avoid double-increment:
// - if releaseMarkerKey exists: no-op
// - else: delete holdKey (if still present), increment available by 1, set marker with TTL
const releaseLua = `
if redis.call('EXISTS', KEYS[2]) == 1 then
  return {0, redis.call('GET', KEYS[1])}
end
redis.call('DEL', KEYS[3])
local newAvail = redis.call('INCR', KEYS[1])
redis.call('SET', KEYS[2], '1', 'PX', ARGV[1])
return {1, newAvail}
`

