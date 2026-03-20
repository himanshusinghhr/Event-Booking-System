package storage

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
)

func EnsureSchema(ctx context.Context, pool *pgxpool.Pool) error {
	// Idempotent schema creation for a take-home submission.
	sql := `
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS events (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  name text NOT NULL,
  capacity integer NOT NULL CHECK (capacity >= 0),
  booked_count integer NOT NULL DEFAULT 0 CHECK (booked_count >= 0),
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS bookings (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  event_id uuid NOT NULL REFERENCES events(id) ON DELETE CASCADE,
  user_id text NOT NULL,
  status text NOT NULL CHECK (status IN ('HELD','CANCELLED','EXPIRED')),
  hold_expires_at timestamptz NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  cancelled_at timestamptz,
  expired_at timestamptz
);

CREATE INDEX IF NOT EXISTS bookings_user_status_idx ON bookings(user_id, status);
CREATE INDEX IF NOT EXISTS bookings_event_status_idx ON bookings(event_id, status);
CREATE INDEX IF NOT EXISTS bookings_hold_expired_idx ON bookings(status, hold_expires_at);

CREATE TABLE IF NOT EXISTS audit_logs (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  operation_type text NOT NULL,
  event_id uuid REFERENCES events(id) ON DELETE SET NULL,
  booking_id uuid,
  user_id text,
  outcome text NOT NULL CHECK (outcome IN ('SUCCESS','FAILURE')),
  error_message text,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS audit_logs_event_idx ON audit_logs(event_id, created_at);
`
	_, err := pool.Exec(ctx, sql)
	return err
}

func SeedEventsIfEmpty(ctx context.Context, pool *pgxpool.Pool) error {
	var count int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM events`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	// Seed stable IDs to make manual testing easier.
	seed := []struct {
		id       string
		name     string
		capacity int
	}{
		{"00000000-0000-0000-0000-000000000001", "GoConf 2026", 5},
		{"00000000-0000-0000-0000-000000000002", "React Summit", 3},
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	for _, e := range seed {
		if _, err := tx.Exec(ctx,
			`INSERT INTO events (id, name, capacity, booked_count) VALUES ($1,$2,$3,0)
			 ON CONFLICT (id) DO NOTHING`,
			e.id, e.name, e.capacity,
		); err != nil {
			return fmt.Errorf("seed insert: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return nil
}

