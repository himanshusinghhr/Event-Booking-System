package models

import (
	"time"

	"github.com/google/uuid"
)

type Booking struct {
	ID          uuid.UUID  `json:"id"`
	EventID     uuid.UUID  `json:"event_id"`
	UserID      string     `json:"user_id"`
	Seats       []string   `json:"seats"` // e.g. ["A1", "A2", "B3"]
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	CancelledAt *time.Time `json:"cancelled_at,omitempty"`
}

// BookRequest is the payload for POST /api/v1/events/{id}/book.
// Frontend passes specific seat labels.
type BookRequest struct {
	UserID string   `json:"user_id"`
	Seats  []string `json:"seats"` // e.g. ["A1", "A2", "A3"]
}

type CancelResponse struct {
	BookingID     uuid.UUID `json:"booking_id"`
	Status        string    `json:"status"`
	SeatsReleased []string  `json:"seats_released"`
}
