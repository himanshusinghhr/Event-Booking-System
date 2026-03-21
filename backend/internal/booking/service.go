package booking

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/himanshusingh/event-booking/internal/audit"
	"github.com/himanshusingh/event-booking/internal/cache"
	"github.com/himanshusingh/event-booking/internal/models"
	"github.com/himanshusingh/event-booking/internal/repository"
)

// ErrSeatsTaken is returned when one or more requested seats are already booked or locked.
var ErrSeatsTaken = errors.New("one or more seats are already taken")

// ErrAlreadyCancelled is returned when trying to cancel an already-cancelled booking.
var ErrAlreadyCancelled = errors.New("booking already cancelled")

// ErrEventHasActiveBookings is kept for backwards compatibility with HTTP handlers, though no longer returned by the service.
var ErrEventHasActiveBookings = errors.New("event has active bookings, cancel them first")

// Service orchestrates the seat-based booking lifecycle:
//
//  1. Acquire Redis locks on each requested seat (prevent concurrent double-booking)
//  2. PostgreSQL transaction: mark seats as booked, insert booking, increment booked_count
//  3. Invalidate cache
//  4. Fire audit log (async, non-blocking)
//  5. Release Redis locks
type Service struct {
	eventRepo   *repository.EventRepo
	bookingRepo *repository.BookingRepo
	seatRepo    *repository.SeatRepo
	seatLock    *cache.SeatLock
	eventCache  *cache.EventCache
	auditLogger *audit.Logger
}

func newService(
	eventRepo *repository.EventRepo,
	bookingRepo *repository.BookingRepo,
	seatRepo *repository.SeatRepo,
	seatLock *cache.SeatLock,
	eventCache *cache.EventCache,
	auditLogger *audit.Logger,
) *Service {
	return &Service{
		eventRepo:   eventRepo,
		bookingRepo: bookingRepo,
		seatRepo:    seatRepo,
		seatLock:    seatLock,
		eventCache:  eventCache,
		auditLogger: auditLogger,
	}
}

// Book acquires per-seat Redis locks, then atomically reserves seats in PostgreSQL.
//
// Flow:
//
//	Lock seats A1,A2,A3 (Redis SetNX per seat, 8-min TTL)
//	  → BEGIN tx
//	    → UPDATE event_seats SET status='booked' WHERE status='available' (race-safe)
//	    → INSERT booking with seats array
//	    → UPDATE events SET booked_count += len(seats)
//	  → COMMIT
//	  → Invalidate cache
//	  → Audit log (async)
//	  → Release locks
func (s *Service) Book(ctx context.Context, eventID uuid.UUID, userID string, seats []string) (*models.Booking, error) {
	eventIDStr := eventID.String()
	seatsStr := models.SeatsToString(seats)

	// Phase 1: Acquire Redis lock on each seat
	acquired, err := s.seatLock.AcquireSeats(ctx, eventIDStr, seats, userID)
	if err != nil {
		s.auditLogger.Log(models.AuditLog{
			EventID: eventIDStr,
			UserID:  userID,
			Action:  "book_failed",
			Reason:  fmt.Sprintf("lock failed: %v", err),
			Seats:   seatsStr,
		})
		return nil, fmt.Errorf("%w: %v", ErrSeatsTaken, err)
	}
	// Always release locks when done
	defer s.seatLock.ReleaseSeats(ctx, eventIDStr, acquired)

	// Phase 2: PostgreSQL transaction
	tx, err := s.eventRepo.BeginTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// Insert booking first to get the booking ID for seat assignment
	booking, err := s.bookingRepo.Create(ctx, tx, eventID, userID, seats)
	if err != nil {
		return nil, fmt.Errorf("create booking: %w", err)
	}

	// Mark seats as booked — returns how many were actually updated
	updated, err := s.seatRepo.BookSeats(ctx, tx, eventID, booking.ID, seats)
	if err != nil {
		return nil, fmt.Errorf("book seats: %w", err)
	}
	if updated != len(seats) {
		// Some seats were already taken (race condition between Redis lock and DB)
		s.auditLogger.Log(models.AuditLog{
			EventID: eventIDStr,
			UserID:  userID,
			Action:  "book_failed",
			Reason:  fmt.Sprintf("only %d of %d seats available", updated, len(seats)),
			Seats:   seatsStr,
		})
		return nil, fmt.Errorf("%w: requested seats %v are already booked", ErrSeatsTaken, seats)
	}

	// Update the event's booked_count
	if err := s.eventRepo.IncrementBooked(ctx, tx, eventID, len(seats)); err != nil {
		s.auditLogger.Log(models.AuditLog{
			EventID: eventIDStr,
			UserID:  userID,
			Action:  "book_failed",
			Reason:  "capacity exceeded",
			Seats:   seatsStr,
		})
		return nil, ErrSeatsTaken
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}

	// Phase 3: Invalidate cache
	s.eventCache.Invalidate(ctx, eventIDStr)

	// Phase 4: Audit log (fire-and-forget)
	s.auditLogger.Log(models.AuditLog{
		EventID:   eventIDStr,
		BookingID: booking.ID.String(),
		UserID:    userID,
		Action:    "book",
		Seats:     seatsStr,
	})

	return booking, nil
}

// Cancel atomically cancels a booking, releases all its seats, and decrements booked_count.
func (s *Service) Cancel(ctx context.Context, bookingID uuid.UUID) (*models.Booking, error) {
	tx, err := s.eventRepo.BeginTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// Cancel the booking (UPDATE status='cancelled' WHERE status='confirmed')
	booking, err := s.bookingRepo.Cancel(ctx, tx, bookingID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			s.auditLogger.Log(models.AuditLog{
				BookingID: bookingID.String(),
				Action:    "cancel_failed",
				Reason:    "not found or already cancelled",
			})
			return nil, ErrAlreadyCancelled
		}
		return nil, fmt.Errorf("cancel booking: %w", err)
	}

	// Release all seats back to 'available'
	if err := s.seatRepo.ReleaseSeats(ctx, tx, booking.EventID, bookingID); err != nil {
		return nil, fmt.Errorf("release seats: %w", err)
	}

	// Decrement event's booked_count
	if err := s.eventRepo.DecrementBooked(ctx, tx, booking.EventID, len(booking.Seats)); err != nil {
		return nil, fmt.Errorf("decrement booked: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}

	// Invalidate cache
	s.eventCache.Invalidate(ctx, booking.EventID.String())

	// Audit log
	s.auditLogger.Log(models.AuditLog{
		EventID:   booking.EventID.String(),
		BookingID: bookingID.String(),
		UserID:    booking.UserID,
		Action:    "cancel",
		Seats:     models.SeatsToString(booking.Seats),
	})

	return booking, nil
}

// CreateEvent creates an event AND generates all its seat rows in one transaction.
func (s *Service) CreateEvent(ctx context.Context, req *models.CreateEventRequest) (*models.Event, error) {
	tx, err := s.eventRepo.BeginTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	event, err := s.eventRepo.Create(ctx, tx, req)
	if err != nil {
		return nil, fmt.Errorf("create event: %w", err)
	}

	// Generate all seat rows (e.g. 10 rows x 10 seats = 100 rows in event_seats)
	if err := s.seatRepo.GenerateSeats(ctx, tx, event.ID, req.Rows, req.SeatsPerRow); err != nil {
		return nil, fmt.Errorf("generate seats: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}

	return event, nil
}

// DeleteEvent removes an event and all its seats/bookings in one transaction.
// Automatically logs cancellation for all active bookings before deletion.
func (s *Service) DeleteEvent(ctx context.Context, eventID uuid.UUID) error {
	eventIDStr := eventID.String()

	// Check the event exists
	_, err := s.eventRepo.GetByID(ctx, eventID)
	if err != nil {
		return fmt.Errorf("event not found: %w", err)
	}

	tx, err := s.eventRepo.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// Fetch all bookings to log their automatic cancellation
	rows, err := tx.Query(ctx, `SELECT id, user_id, seats FROM bookings WHERE event_id = $1`, eventID)
	if err == nil {
		type bInfo struct {
			ID    uuid.UUID
			User  string
			Seats []string
		}
		var toLog []bInfo
		for rows.Next() {
			var b bInfo
			if err := rows.Scan(&b.ID, &b.User, &b.Seats); err == nil {
				toLog = append(toLog, b)
			}
		}
		rows.Close() // Close before executing further queries

		for _, b := range toLog {
			s.auditLogger.Log(models.AuditLog{
				EventID:   eventIDStr,
				BookingID: b.ID.String(),
				UserID:    b.User,
				Action:    "cancel",
				Reason:    "event_deleted",
				Seats:     models.SeatsToString(b.Seats),
			})
		}
	}

	// Delete order matters due to foreign keys: seats → bookings → event
	if err := s.seatRepo.DeleteByEventID(ctx, tx, eventID); err != nil {
		return fmt.Errorf("delete seats: %w", err)
	}
	if err := s.bookingRepo.DeleteByEventID(ctx, tx, eventID); err != nil {
		return fmt.Errorf("delete bookings: %w", err)
	}
	if err := s.eventRepo.Delete(ctx, tx, eventID); err != nil {
		return fmt.Errorf("delete event: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}

	// Invalidate cache
	s.eventCache.Invalidate(ctx, eventIDStr)

	// Audit log
	s.auditLogger.Log(models.AuditLog{
		EventID: eventIDStr,
		Action:  "delete_event",
	})

	return nil
}
