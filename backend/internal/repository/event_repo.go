package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/himanshusingh/event-booking/internal/models"
)

type EventRepo struct {
	pool *pgxpool.Pool
}

func newEventRepo(pool *pgxpool.Pool) *EventRepo {
	return &EventRepo{pool: pool}
}

func (r *EventRepo) Create(ctx context.Context, tx pgx.Tx, req *models.CreateEventRequest) (*models.Event, error) {
	totalCapacity := req.Rows * req.SeatsPerRow
	var e models.Event
	err := tx.QueryRow(ctx,
		`INSERT INTO events (name, description, venue, event_date, rows, seats_per_row, total_capacity)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING id, name, description, venue, event_date, rows, seats_per_row, total_capacity, booked_count, created_at, updated_at`,
		req.Name, req.Description, req.Venue, req.EventDate, req.Rows, req.SeatsPerRow, totalCapacity,
	).Scan(&e.ID, &e.Name, &e.Description, &e.Venue, &e.EventDate,
		&e.Rows, &e.SeatsPerRow, &e.TotalCapacity, &e.BookedCount, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert event: %w", err)
	}
	return &e, nil
}

func (r *EventRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Event, error) {
	var e models.Event
	err := r.pool.QueryRow(ctx,
		`SELECT id, name, description, venue, event_date, rows, seats_per_row, total_capacity, booked_count, created_at, updated_at
		 FROM events WHERE id = $1`, id,
	).Scan(&e.ID, &e.Name, &e.Description, &e.Venue, &e.EventDate,
		&e.Rows, &e.SeatsPerRow, &e.TotalCapacity, &e.BookedCount, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("get event: %w", err)
	}
	return &e, nil
}

func (r *EventRepo) List(ctx context.Context, limit, offset int) ([]*models.Event, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, description, venue, event_date, rows, seats_per_row, total_capacity, booked_count, created_at, updated_at
		 FROM events ORDER BY event_date ASC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list events: %w", err)
	}
	defer rows.Close()

	var events []*models.Event
	for rows.Next() {
		var e models.Event
		if err := rows.Scan(&e.ID, &e.Name, &e.Description, &e.Venue, &e.EventDate,
			&e.Rows, &e.SeatsPerRow, &e.TotalCapacity, &e.BookedCount, &e.CreatedAt, &e.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan event: %w", err)
		}
		events = append(events, &e)
	}
	return events, nil
}

// IncrementBooked atomically increments booked_count by the given number of seats.
func (r *EventRepo) IncrementBooked(ctx context.Context, tx pgx.Tx, eventID uuid.UUID, seatCount int) error {
	tag, err := tx.Exec(ctx,
		`UPDATE events
		 SET booked_count = booked_count + $1, updated_at = NOW()
		 WHERE id = $2 AND booked_count + $1 <= total_capacity`,
		seatCount, eventID)
	if err != nil {
		return fmt.Errorf("increment booked: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("capacity exceeded")
	}
	return nil
}

// DecrementBooked atomically decrements booked_count when seats are released.
func (r *EventRepo) DecrementBooked(ctx context.Context, tx pgx.Tx, eventID uuid.UUID, seatCount int) error {
	tag, err := tx.Exec(ctx,
		`UPDATE events
		 SET booked_count = booked_count - $1, updated_at = NOW()
		 WHERE id = $2 AND booked_count - $1 >= 0`, seatCount, eventID)
	if err != nil {
		return fmt.Errorf("decrement booked: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("decrement booked: no rows affected")
	}
	return nil
}

// Delete removes an event. Must be called after deleting seats and bookings.
func (r *EventRepo) Delete(ctx context.Context, tx pgx.Tx, eventID uuid.UUID) error {
	tag, err := tx.Exec(ctx, `DELETE FROM events WHERE id = $1`, eventID)
	if err != nil {
		return fmt.Errorf("delete event: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("event not found")
	}
	return nil
}

// BeginTx starts a new transaction.
func (r *EventRepo) BeginTx(ctx context.Context) (pgx.Tx, error) {
	return r.pool.Begin(ctx)
}
