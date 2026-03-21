package models

import (
	"time"

	"github.com/google/uuid"
)

type Event struct {
	ID            uuid.UUID `json:"id"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	Venue         string    `json:"venue"`
	EventDate     time.Time `json:"event_date"`
	Rows          int       `json:"rows"`          // Number of rows (A, B, C, ...)
	SeatsPerRow   int       `json:"seats_per_row"` // Seats per row (1, 2, 3, ...)
	TotalCapacity int       `json:"total_capacity"`
	BookedCount   int       `json:"booked_count"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (e *Event) RemainingCapacity() int {
	return e.TotalCapacity - e.BookedCount
}

type CreateEventRequest struct {
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Venue       string    `json:"venue"`
	EventDate   time.Time `json:"event_date"`
	Rows        int       `json:"rows"`          // e.g. 10 → rows A through J
	SeatsPerRow int       `json:"seats_per_row"` // e.g. 10 → seats 1 through 10
}

type EventResponse struct {
	ID                uuid.UUID `json:"id"`
	Name              string    `json:"name"`
	Description       string    `json:"description"`
	Venue             string    `json:"venue"`
	EventDate         time.Time `json:"event_date"`
	Rows              int       `json:"rows"`
	SeatsPerRow       int       `json:"seats_per_row"`
	TotalCapacity     int       `json:"total_capacity"`
	BookedCount       int       `json:"booked_count"`
	RemainingCapacity int       `json:"remaining_capacity"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

func NewEventResponse(e *Event) *EventResponse {
	return &EventResponse{
		ID:                e.ID,
		Name:              e.Name,
		Description:       e.Description,
		Venue:             e.Venue,
		EventDate:         e.EventDate,
		Rows:              e.Rows,
		SeatsPerRow:       e.SeatsPerRow,
		TotalCapacity:     e.TotalCapacity,
		BookedCount:       e.BookedCount,
		RemainingCapacity: e.RemainingCapacity(),
		CreatedAt:         e.CreatedAt,
		UpdatedAt:         e.UpdatedAt,
	}
}

// SeatLabel generates a label like "A1", "B5", "J10".
// Row 0 = 'A', Row 1 = 'B', etc.
func SeatLabel(row, seat int) string {
	return string(rune('A'+row)) + seatNum(seat)
}

func seatNum(n int) string {
	// 1-indexed seat number
	s := n + 1
	if s < 10 {
		return string(rune('0'+s))
	}
	return string(rune('0'+s/10)) + string(rune('0'+s%10))
}

// EventSeat represents a single seat in an event's layout.
type EventSeat struct {
	EventID   uuid.UUID  `json:"event_id"`
	SeatLabel string     `json:"seat_label"` // e.g. "A1", "B5"
	Status    string     `json:"status"`     // available, booked
	BookingID *uuid.UUID `json:"booking_id,omitempty"`
}
