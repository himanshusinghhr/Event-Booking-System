package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/himanshusingh/event-booking/internal/models"
)

type BookingRepo struct {
	pool *pgxpool.Pool
}

func newBookingRepo(pool *pgxpool.Pool) *BookingRepo {
	return &BookingRepo{pool: pool}
}

func (r *BookingRepo) Create(ctx context.Context, tx pgx.Tx, eventID uuid.UUID, userID string, seats []string) (*models.Booking, error) {
	var b models.Booking
	err := tx.QueryRow(ctx,
		`INSERT INTO bookings (event_id, user_id, seats, status)
		 VALUES ($1, $2, $3, 'confirmed')
		 RETURNING id, event_id, user_id, seats, status, created_at, cancelled_at`,
		eventID, userID, seats,
	).Scan(&b.ID, &b.EventID, &b.UserID, &b.Seats, &b.Status, &b.CreatedAt, &b.CancelledAt)
	if err != nil {
		return nil, fmt.Errorf("insert booking: %w", err)
	}
	return &b, nil
}

// Cancel sets a booking to 'cancelled' and returns it (to get seats for release).
func (r *BookingRepo) Cancel(ctx context.Context, tx pgx.Tx, bookingID uuid.UUID) (*models.Booking, error) {
	var b models.Booking
	now := time.Now()
	err := tx.QueryRow(ctx,
		`UPDATE bookings
		 SET status = 'cancelled', cancelled_at = $1
		 WHERE id = $2 AND status = 'confirmed'
		 RETURNING id, event_id, user_id, seats, status, created_at, cancelled_at`,
		now, bookingID,
	).Scan(&b.ID, &b.EventID, &b.UserID, &b.Seats, &b.Status, &b.CreatedAt, &b.CancelledAt)
	if err != nil {
		return nil, fmt.Errorf("cancel booking: %w", err)
	}
	return &b, nil
}

// DeleteByEventID removes all bookings for an event.
func (r *BookingRepo) DeleteByEventID(ctx context.Context, tx pgx.Tx, eventID uuid.UUID) error {
	_, err := tx.Exec(ctx, `DELETE FROM bookings WHERE event_id = $1`, eventID)
	if err != nil {
		return fmt.Errorf("delete bookings: %w", err)
	}
	return nil
}

func (r *BookingRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Booking, error) {
	var b models.Booking
	err := r.pool.QueryRow(ctx,
		`SELECT id, event_id, user_id, seats, status, created_at, cancelled_at
		 FROM bookings WHERE id = $1`, id,
	).Scan(&b.ID, &b.EventID, &b.UserID, &b.Seats, &b.Status, &b.CreatedAt, &b.CancelledAt)
	if err != nil {
		return nil, fmt.Errorf("get booking: %w", err)
	}
	return &b, nil
}

func (r *BookingRepo) ListByUserID(ctx context.Context, userID string) ([]*models.Booking, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, event_id, user_id, seats, status, created_at, cancelled_at
		 FROM bookings WHERE user_id = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, fmt.Errorf("list bookings by user: %w", err)
	}
	defer rows.Close()
	return scanBookings(rows)
}

func (r *BookingRepo) ListByEventID(ctx context.Context, eventID uuid.UUID) ([]*models.Booking, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, event_id, user_id, seats, status, created_at, cancelled_at
		 FROM bookings WHERE event_id = $1 ORDER BY created_at DESC`, eventID)
	if err != nil {
		return nil, fmt.Errorf("list bookings by event: %w", err)
	}
	defer rows.Close()
	return scanBookings(rows)
}

func scanBookings(rows pgx.Rows) ([]*models.Booking, error) {
	var bookings []*models.Booking
	for rows.Next() {
		var b models.Booking
		if err := rows.Scan(&b.ID, &b.EventID, &b.UserID, &b.Seats, &b.Status, &b.CreatedAt, &b.CancelledAt); err != nil {
			return nil, fmt.Errorf("scan booking: %w", err)
		}
		bookings = append(bookings, &b)
	}
	return bookings, nil
}
