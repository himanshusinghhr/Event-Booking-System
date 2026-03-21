package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const lockTTL = 8 * time.Minute

// SeatLock provides distributed locking for individual seats using Redis SetNX.
// When a user wants to book seats A1, A2, A3 — we lock each seat individually.
// If any lock fails (seat already being booked by someone else), we release
// all acquired locks and fail fast.
type SeatLock struct {
	client *redis.Client
}

func newSeatLock(client *redis.Client) *SeatLock {
	return &SeatLock{client: client}
}

// AcquireSeats attempts to lock all requested seats for the given event.
// Returns (acquired seats, error). If any seat is already locked, all acquired
// locks are released and the list of conflicting seats is returned in the error.
//
// This is the BookMyShow pattern: SetNX per seat with 8-min TTL.
// If the process crashes, locks auto-expire (self-healing).
func (l *SeatLock) AcquireSeats(ctx context.Context, eventID string, seatLabels []string, userID string) ([]string, error) {
	var acquired []string

	for _, seat := range seatLabels {
		key := seatLockKey(eventID, seat)
		ok, err := l.client.SetNX(ctx, key, userID, lockTTL).Result()
		if err != nil {
			// Redis error — release what we got and fail
			l.ReleaseSeats(ctx, eventID, acquired)
			return nil, fmt.Errorf("acquire lock for seat %s: %w", seat, err)
		}
		if !ok {
			// Seat already locked by someone else — release all and fail
			l.ReleaseSeats(ctx, eventID, acquired)
			return nil, fmt.Errorf("seat %s is already being booked by another user", seat)
		}
		acquired = append(acquired, seat)
	}

	return acquired, nil
}

// ReleaseSeats explicitly releases locks for the given seats.
func (l *SeatLock) ReleaseSeats(ctx context.Context, eventID string, seatLabels []string) {
	for _, seat := range seatLabels {
		l.client.Del(ctx, seatLockKey(eventID, seat))
	}
}

func seatLockKey(eventID, seatLabel string) string {
	return fmt.Sprintf("lock:seat:%s:%s", eventID, seatLabel)
}
