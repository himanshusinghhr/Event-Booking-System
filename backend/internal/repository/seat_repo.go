package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/himanshusingh/event-booking/internal/models"
)

// SeatRepo manages the event_seats table — the per-seat source of truth.
type SeatRepo struct {
	pool *pgxpool.Pool
}

func newSeatRepo(pool *pgxpool.Pool) *SeatRepo {
	return &SeatRepo{pool: pool}
}

// GenerateSeats inserts all seat rows for a newly created event.
// For an event with 10 rows x 10 seats, this inserts 100 rows.
func (r *SeatRepo) GenerateSeats(ctx context.Context, tx pgx.Tx, eventID uuid.UUID, rows, seatsPerRow int) error {
	for row := 0; row < rows; row++ {
		for seat := 0; seat < seatsPerRow; seat++ {
			label := models.SeatLabel(row, seat)
			_, err := tx.Exec(ctx,
				`INSERT INTO event_seats (event_id, seat_label, status) VALUES ($1, $2, 'available')`,
				eventID, label)
			if err != nil {
				return fmt.Errorf("insert seat %s: %w", label, err)
			}
		}
	}
	return nil
}

// GetAvailableSeats returns all seats for an event with their status.
func (r *SeatRepo) GetAvailableSeats(ctx context.Context, eventID uuid.UUID) ([]*models.EventSeat, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT event_id, seat_label, status, booking_id
		 FROM event_seats WHERE event_id = $1 ORDER BY seat_label`, eventID)
	if err != nil {
		return nil, fmt.Errorf("get seats: %w", err)
	}
	defer rows.Close()

	var seats []*models.EventSeat
	for rows.Next() {
		var s models.EventSeat
		if err := rows.Scan(&s.EventID, &s.SeatLabel, &s.Status, &s.BookingID); err != nil {
			return nil, fmt.Errorf("scan seat: %w", err)
		}
		seats = append(seats, &s)
	}
	return seats, nil
}

// BookSeats atomically marks the requested seats as 'booked' and assigns the booking ID.
// Returns the number of seats actually updated. If this is less than len(seatLabels),
// some seats were already taken (race condition detected).
func (r *SeatRepo) BookSeats(ctx context.Context, tx pgx.Tx, eventID, bookingID uuid.UUID, seatLabels []string) (int, error) {
	tag, err := tx.Exec(ctx,
		`UPDATE event_seats
		 SET status = 'booked', booking_id = $1
		 WHERE event_id = $2 AND seat_label = ANY($3) AND status = 'available'`,
		bookingID, eventID, seatLabels)
	if err != nil {
		return 0, fmt.Errorf("book seats: %w", err)
	}
	return int(tag.RowsAffected()), nil
}

// DeleteByEventID removes all seats for an event.
func (r *SeatRepo) DeleteByEventID(ctx context.Context, tx pgx.Tx, eventID uuid.UUID) error {
	_, err := tx.Exec(ctx, `DELETE FROM event_seats WHERE event_id = $1`, eventID)
	if err != nil {
		return fmt.Errorf("delete seats: %w", err)
	}
	return nil
}

// ReleaseSeats marks seats back to 'available' when a booking is cancelled.
func (r *SeatRepo) ReleaseSeats(ctx context.Context, tx pgx.Tx, eventID, bookingID uuid.UUID) error {
	_, err := tx.Exec(ctx,
		`UPDATE event_seats
		 SET status = 'available', booking_id = NULL
		 WHERE event_id = $1 AND booking_id = $2`,
		eventID, bookingID)
	if err != nil {
		return fmt.Errorf("release seats: %w", err)
	}
	return nil
}
