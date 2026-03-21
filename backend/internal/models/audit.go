package models

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

type AuditLog struct {
	ID        uuid.UUID `json:"id"`
	EventID   string    `json:"event_id"`
	BookingID string    `json:"booking_id"`
	UserID    string    `json:"user_id"`
	Action    string    `json:"action"` // book, cancel, book_failed, cancel_failed
	Reason    string    `json:"reason"`
	Seats     string    `json:"seats"` // comma-separated seat labels, e.g. "A1,A2,B3"
	CreatedAt time.Time `json:"created_at"`
}

// SeatsToString joins seat labels for audit storage.
func SeatsToString(seats []string) string {
	return strings.Join(seats, ",")
}
