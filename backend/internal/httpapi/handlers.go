package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type apiError struct {
	Error   string `json:"error,omitempty"`
	Message string `json:"message"`
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleListEvents(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	rows, err := s.pool.Pool.Query(ctx, `SELECT id, name, capacity, booked_count FROM events ORDER BY created_at ASC`)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiError{Error: "DB_ERROR", Message: "Failed to load events"})
		return
	}
	defer rows.Close()

	events := make([]any, 0)
	for rows.Next() {
		var id uuid.UUID
		var name string
		var capacity int
		var booked int
		if err := rows.Scan(&id, &name, &capacity, &booked); err != nil {
			writeJSON(w, http.StatusInternalServerError, apiError{Error: "DB_ERROR", Message: "Failed to read events"})
			return
		}

		remaining := int(capacity - booked)
		availKey := "event:" + id.String() + ":available"
		// Best-effort: use Redis counter if present.
		if v, err := s.redis.GetInt(ctx, availKey); err == nil {
			if v >= 0 {
				remaining = v
			}
		}

		events = append(events, map[string]any{
			"id":             id.String(),
			"name":           name,
			"capacity":      capacity,
			"bookedCount":   booked,
			"remainingSpots": remaining,
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{"events": events})
}

func (s *Server) handleBook(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID := userIDFromHeader(r)
	if userID == "" {
		writeJSON(w, http.StatusBadRequest, apiError{Error: "MISSING_USER", Message: "Missing x-user-id header"})
		return
	}

	eventIDStr := chi.URLParam(r, "eventID")
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: "INVALID_EVENT", Message: "Invalid event id"})
		return
	}

	bookingID := uuid.New()
	holdTTL := time.Duration(s.holdTTL)

	ok, err := s.redis.HoldSpot(ctx, eventID.String(), bookingID.String(), userID, holdTTL)
	if err != nil {
		_ = s.insertAuditBestEffort(ctx, map[string]any{
			"operation_type": "BOOK",
			"event_id":       eventIDStr,
			"booking_id":     bookingID.String(),
			"user_id":        userID,
			"outcome":        "FAILURE",
			"error_message":  "Redis error: " + err.Error(),
		})
		writeJSON(w, http.StatusInternalServerError, apiError{Error: "REDIS_ERROR", Message: "Failed to hold capacity"})
		return
	}
	if !ok {
		_ = s.insertAuditBestEffort(ctx, map[string]any{
			"operation_type": "BOOK",
			"event_id":       eventIDStr,
			"booking_id":     bookingID.String(),
			"user_id":        userID,
			"outcome":        "FAILURE",
			"error_message":  "SOLD_OUT",
		})
		writeJSON(w, http.StatusConflict, apiError{Error: "SOLD_OUT", Message: "Sold out"})
		return
	}

	// DB transaction: insert HELD booking + increment booked_count, with a conditional capacity guard.
	tx, err := s.pool.Pool.Begin(ctx)
	if err != nil {
		// rollback Redis hold
		_, _ = s.redis.ReleaseSpot(ctx, eventID.String(), bookingID.String())
		writeJSON(w, http.StatusInternalServerError, apiError{Error: "DB_ERROR", Message: "Failed to start transaction"})
		return
	}

	holdExpiresAt := time.Now().Add(holdTTL).UTC()

	defer func() { _ = tx.Rollback(ctx) }()

	_, err = tx.Exec(ctx,
		`INSERT INTO bookings (id, event_id, user_id, status, hold_expires_at)
         VALUES ($1, $2, $3, 'HELD', $4)`,
		bookingID, eventID, userID, holdExpiresAt,
	)
	if err != nil {
		_, _ = s.redis.ReleaseSpot(ctx, eventID.String(), bookingID.String())
		_ = s.insertAuditBestEffort(ctx, map[string]any{
			"operation_type": "BOOK",
			"event_id":       uuidToString(eventID),
			"booking_id":     bookingID.String(),
			"user_id":        userID,
			"outcome":        "FAILURE",
			"error_message":  "DB insert booking failed: " + err.Error(),
		})
		writeJSON(w, http.StatusInternalServerError, apiError{Error: "DB_ERROR", Message: "Failed to create booking"})
		return
	}

	tag, err := tx.Exec(ctx,
		`UPDATE events
         SET booked_count = booked_count + 1
         WHERE id = $1 AND booked_count < capacity`,
		eventID,
	)
	if err != nil {
		_, _ = s.redis.ReleaseSpot(ctx, eventID.String(), bookingID.String())
		_ = s.insertAuditBestEffort(ctx, map[string]any{
			"operation_type": "BOOK",
			"event_id":       uuidToString(eventID),
			"booking_id":     bookingID.String(),
			"user_id":        userID,
			"outcome":        "FAILURE",
			"error_message":  "DB update events failed: " + err.Error(),
		})
		writeJSON(w, http.StatusInternalServerError, apiError{Error: "DB_ERROR", Message: "Failed to update capacity"})
		return
	}

	if tag.RowsAffected() == 0 {
		_, _ = s.redis.ReleaseSpot(ctx, eventID.String(), bookingID.String())
		_ = s.insertAuditBestEffort(ctx, map[string]any{
			"operation_type": "BOOK",
			"event_id":       uuidToString(eventID),
			"booking_id":     bookingID.String(),
			"user_id":        userID,
			"outcome":        "FAILURE",
			"error_message":  "Capacity guard rejected",
		})
		writeJSON(w, http.StatusConflict, apiError{Error: "SOLD_OUT", Message: "Sold out"})
		return
	}

	if _, err := tx.Exec(ctx,
		`INSERT INTO audit_logs (operation_type, event_id, booking_id, user_id, outcome, error_message)
         VALUES ($1,$2,$3,$4,'SUCCESS',NULL)`,
		"BOOK", eventID, bookingID, userID,
	); err != nil {
		// If audit insert fails, we still want correctness; but treat as failure for simplicity.
		_, _ = s.redis.ReleaseSpot(ctx, eventID.String(), bookingID.String())
		_ = s.insertAuditBestEffort(ctx, map[string]any{
			"operation_type": "BOOK",
			"event_id":       uuidToString(eventID),
			"booking_id":     bookingID.String(),
			"user_id":        userID,
			"outcome":        "FAILURE",
			"error_message":  "Audit insert failed after booking: " + err.Error(),
		})
		writeJSON(w, http.StatusInternalServerError, apiError{Error: "AUDIT_ERROR", Message: "Audit log failed"})
		return
	}

	if err := tx.Commit(ctx); err != nil {
		_, _ = s.redis.ReleaseSpot(ctx, eventID.String(), bookingID.String())
		_ = s.insertAuditBestEffort(ctx, map[string]any{
			"operation_type": "BOOK",
			"event_id":       uuidToString(eventID),
			"booking_id":     bookingID.String(),
			"user_id":        userID,
			"outcome":        "FAILURE",
			"error_message":  "DB commit failed: " + err.Error(),
		})
		writeJSON(w, http.StatusInternalServerError, apiError{Error: "DB_ERROR", Message: "Transaction commit failed"})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"bookingId": bookingID.String(),
		"eventId":   eventID.String(),
	})
}

func (s *Server) handleMyBookings(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := userIDFromHeader(r)
	if userID == "" {
		writeJSON(w, http.StatusBadRequest, apiError{Error: "MISSING_USER", Message: "Missing x-user-id header"})
		return
	}

	rows, err := s.pool.Pool.Query(ctx, `SELECT id, event_id, status, created_at FROM bookings WHERE user_id = $1 AND status = 'HELD' ORDER BY created_at DESC`, userID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiError{Error: "DB_ERROR", Message: "Failed to load bookings"})
		return
	}
	defer rows.Close()

	bookings := make([]any, 0)
	for rows.Next() {
		var bookingID uuid.UUID
		var eventID uuid.UUID
		var status string
		var createdAt time.Time
		if err := rows.Scan(&bookingID, &eventID, &status, &createdAt); err != nil {
			writeJSON(w, http.StatusInternalServerError, apiError{Error: "DB_ERROR", Message: "Failed to read bookings"})
			return
		}
		bookings = append(bookings, map[string]any{
			"id":       bookingID.String(),
			"eventId":  eventID.String(),
			"status":   status,
			"createdAt": createdAt.Format(time.RFC3339),
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{"bookings": bookings})
}

func (s *Server) handleCancel(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := userIDFromHeader(r)
	if userID == "" {
		writeJSON(w, http.StatusBadRequest, apiError{Error: "MISSING_USER", Message: "Missing x-user-id header"})
		return
	}

	bookingIDStr := chi.URLParam(r, "bookingID")
	bookingID, err := uuid.Parse(bookingIDStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: "INVALID_BOOKING", Message: "Invalid booking id"})
		return
	}

	// Load booking for authorization + event_id.
	var (
		eventID   uuid.UUID
		statusStr string
	)

	tx, err := s.pool.Pool.Begin(ctx)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiError{Error: "DB_ERROR", Message: "Failed to start transaction"})
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()

	err = tx.QueryRow(ctx,
		`SELECT event_id, status FROM bookings WHERE id=$1 AND user_id=$2 FOR UPDATE`,
		bookingID, userID,
	).Scan(&eventID, &statusStr)

	if err != nil {
		_ = s.insertAuditBestEffort(ctx, map[string]any{
			"operation_type": "CANCEL",
			"event_id":       nil,
			"booking_id":     bookingID.String(),
			"user_id":        userID,
			"outcome":        "FAILURE",
			"error_message":  "booking not found",
		})
		if errors.Is(err, context.Canceled) {
			writeJSON(w, http.StatusRequestTimeout, apiError{Error: "CANCELLED", Message: "Request cancelled"})
			return
		}
		writeJSON(w, http.StatusNotFound, apiError{Error: "NOT_FOUND", Message: "Booking not found"})
		return
	}

	if statusStr != "HELD" {
		_ = s.insertAuditBestEffort(ctx, map[string]any{
			"operation_type": "CANCEL",
			"event_id":       uuidToString(eventID),
			"booking_id":     bookingID.String(),
			"user_id":        userID,
			"outcome":        "FAILURE",
			"error_message":  "booking not cancellable",
		})
		writeJSON(w, http.StatusConflict, apiError{Error: "CANNOT_CANCEL", Message: "Booking not cancellable"})
		return
	}

	// Update DB state first (keeps capacity from exceeding); then release in Redis.
	if _, err := tx.Exec(ctx,
		`UPDATE bookings
         SET status='CANCELLED', cancelled_at=now()
         WHERE id=$1 AND status='HELD'`,
		bookingID,
	); err != nil {
		_ = s.insertAuditBestEffort(ctx, map[string]any{
			"operation_type": "CANCEL",
			"event_id":       uuidToString(eventID),
			"booking_id":     bookingID.String(),
			"user_id":        userID,
			"outcome":        "FAILURE",
			"error_message":  "failed to update booking: " + err.Error(),
		})
		writeJSON(w, http.StatusInternalServerError, apiError{Error: "DB_ERROR", Message: "Failed to cancel booking"})
		return
	}

	tag, err := tx.Exec(ctx,
		`UPDATE events
         SET booked_count = booked_count - 1
         WHERE id=$1 AND booked_count > 0`,
		eventID,
	)
	if err != nil {
		_ = s.insertAuditBestEffort(ctx, map[string]any{
			"operation_type": "CANCEL",
			"event_id":       uuidToString(eventID),
			"booking_id":     bookingID.String(),
			"user_id":        userID,
			"outcome":        "FAILURE",
			"error_message":  "failed to decrement booked_count: " + err.Error(),
		})
		writeJSON(w, http.StatusInternalServerError, apiError{Error: "DB_ERROR", Message: "Failed to decrement capacity"})
		return
	}
	if tag.RowsAffected() == 0 {
		_ = s.insertAuditBestEffort(ctx, map[string]any{
			"operation_type": "CANCEL",
			"event_id":       uuidToString(eventID),
			"booking_id":     bookingID.String(),
			"user_id":        userID,
			"outcome":        "FAILURE",
			"error_message":  "decrement rejected (booked_count=0)",
		})
		writeJSON(w, http.StatusConflict, apiError{Error: "CAPACITY_ERROR", Message: "Capacity state invalid"})
		return
	}

	if _, err := tx.Exec(ctx,
		`INSERT INTO audit_logs (operation_type, event_id, booking_id, user_id, outcome, error_message)
         VALUES ($1,$2,$3,$4,'SUCCESS',NULL)`,
		"CANCEL", eventID, bookingID, userID,
	); err != nil {
		_ = s.insertAuditBestEffort(ctx, map[string]any{
			"operation_type": "CANCEL",
			"event_id":       uuidToString(eventID),
			"booking_id":     bookingID.String(),
			"user_id":        userID,
			"outcome":        "FAILURE",
			"error_message":  "audit log failed: " + err.Error(),
		})
		writeJSON(w, http.StatusInternalServerError, apiError{Error: "AUDIT_ERROR", Message: "Audit log failed"})
		return
	}

	if err := tx.Commit(ctx); err != nil {
		_ = s.insertAuditBestEffort(ctx, map[string]any{
			"operation_type": "CANCEL",
			"event_id":       uuidToString(eventID),
			"booking_id":     bookingID.String(),
			"user_id":        userID,
			"outcome":        "FAILURE",
			"error_message":  "DB commit failed: " + err.Error(),
		})
		writeJSON(w, http.StatusInternalServerError, apiError{Error: "DB_ERROR", Message: "Transaction commit failed"})
		return
	}

	// Release capacity in Redis (idempotent).
	for attempt := 0; attempt < 3; attempt++ {
		_, relErr := s.redis.ReleaseSpot(ctx, eventID.String(), bookingID.String())
		if relErr == nil {
			break
		}
		if attempt == 2 {
			_ = s.insertAuditBestEffort(ctx, map[string]any{
				"operation_type": "CANCEL",
				"event_id":       uuidToString(eventID),
				"booking_id":     bookingID.String(),
				"user_id":        userID,
				"outcome":        "FAILURE",
				"error_message":  "redis release failed: " + relErr.Error(),
			})
			writeJSON(w, http.StatusInternalServerError, apiError{Error: "REDIS_ERROR", Message: "Failed to release Redis capacity"})
			return
		}
		time.Sleep(80 * time.Millisecond)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"bookingId": bookingID.String(),
		"eventId":   eventID.String(),
	})
}

func userIDFromHeader(r *http.Request) string {
	return r.Header.Get("x-user-id")
}

// insertAuditBestEffort inserts an audit log without failing the request.
func (s *Server) insertAuditBestEffort(ctx context.Context, fields map[string]any) error {
	// Only used for “fast failure” cases where we don't have an open transaction.
	_, err := s.pool.Pool.Exec(ctx,
		`INSERT INTO audit_logs (operation_type, event_id, booking_id, user_id, outcome, error_message)
         VALUES ($1,$2,$3,$4,$5,$6)`,
		fields["operation_type"],
		nullUUID(fields["event_id"]),
		nullUUID(fields["booking_id"]),
		fields["user_id"],
		fields["outcome"],
		fields["error_message"],
	)
	return err
}

func uuidToString(id uuid.UUID) string {
	return id.String()
}

func nullUUID(v any) any {
	if v == nil {
		return nil
	}
	if s, ok := v.(string); ok {
		if s == "" {
			return nil
		}
		u, err := uuid.Parse(s)
		if err == nil {
			return u
		}
	}
	return v
}

