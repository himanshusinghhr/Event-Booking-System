package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"
)

func (s *Server) RunExpiryOnce(ctx context.Context) error {
	// Fetch expired HELD bookings (simulates “payment window ended”).
	now := time.Now().UTC()
	rows, err := s.pool.Pool.Query(ctx,
		`SELECT id, event_id, user_id
         FROM bookings
         WHERE status='HELD' AND hold_expires_at < $1
         ORDER BY hold_expires_at ASC
         LIMIT 50`,
		now,
	)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var bookingID uuid.UUID
		var eventID uuid.UUID
		var userID string
		if err := rows.Scan(&bookingID, &eventID, &userID); err != nil {
			continue
		}

		_, relErr := s.redis.ReleaseSpot(ctx, eventID.String(), bookingID.String())
		if relErr != nil {
			_ = s.insertAuditBestEffort(ctx, map[string]any{
				"operation_type": "EXPIRE_RELEASE",
				"event_id":       eventID.String(),
				"booking_id":     bookingID.String(),
				"user_id":        userID,
				"outcome":        "FAILURE",
				"error_message":  "redis release failed: " + relErr.Error(),
			})
			continue
		}

		// Mark booking expired + decrement booked_count. If DB update fails, we retry next tick.
		tx, err := s.pool.Pool.Begin(ctx)
		if err != nil {
			_ = s.insertAuditBestEffort(ctx, map[string]any{
				"operation_type": "EXPIRE_RELEASE",
				"event_id":       eventID.String(),
				"booking_id":     bookingID.String(),
				"user_id":        userID,
				"outcome":        "FAILURE",
				"error_message":  "db begin failed: " + err.Error(),
			})
			continue
		}

		// booking status guard is important for idempotency.
		err = tx.QueryRow(ctx,
			`UPDATE bookings
             SET status='EXPIRED', expired_at=now()
             WHERE id=$1 AND status='HELD'
             RETURNING user_id`,
			bookingID,
		).Scan(&userID)
		if err != nil {
			_ = tx.Rollback(ctx)
			_ = s.insertAuditBestEffort(ctx, map[string]any{
				"operation_type": "EXPIRE_RELEASE",
				"event_id":       eventID.String(),
				"booking_id":     bookingID.String(),
				"user_id":        userID,
				"outcome":        "FAILURE",
				"error_message":  "db status transition failed: " + err.Error(),
			})
			// Booking may already be updated; that's ok.
			continue
		}

		// Decrement booked_count only if the booking transition succeeded.
		_, err = tx.Exec(ctx,
			`UPDATE events
             SET booked_count = booked_count - 1
             WHERE id=$1 AND booked_count > 0`,
			eventID,
		)
		if err != nil {
			_ = tx.Rollback(ctx)
			_ = s.insertAuditBestEffort(ctx, map[string]any{
				"operation_type": "EXPIRE_RELEASE",
				"event_id":       eventID.String(),
				"booking_id":     bookingID.String(),
				"user_id":        userID,
				"outcome":        "FAILURE",
				"error_message":  "db decrement failed: " + err.Error(),
			})
			continue
		}

		if _, err := tx.Exec(ctx,
			`INSERT INTO audit_logs (operation_type, event_id, booking_id, user_id, outcome, error_message)
             VALUES ($1,$2,$3,$4,'SUCCESS',NULL)`,
			"EXPIRE_RELEASE", eventID, bookingID, userID,
		); err != nil {
			_ = tx.Rollback(ctx)
			continue
		}

		if err := tx.Commit(ctx); err != nil {
			_ = s.insertAuditBestEffort(ctx, map[string]any{
				"operation_type": "EXPIRE_RELEASE",
				"event_id":       eventID.String(),
				"booking_id":     bookingID.String(),
				"user_id":        userID,
				"outcome":        "FAILURE",
				"error_message":  "db commit failed: " + err.Error(),
			})
			continue
		}
	}

	return nil
}

// Ensure the file compiles with net/http imported in server.go even if unused.
var _ http.Handler

