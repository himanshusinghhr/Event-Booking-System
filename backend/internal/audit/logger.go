package audit

import (
	"context"
	"log"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/google/uuid"

	"github.com/himanshusingh/event-booking/internal/models"
)

const (
	bufferSize    = 1000
	batchSize     = 100
	flushInterval = 2 * time.Second
)

// Logger provides non-blocking, buffered audit logging to ClickHouse.
// Events are collected via a channel and batch-inserted by a background goroutine.
// This is fire-and-forget — if the channel is full, events are dropped with a warning.
type Logger struct {
	ch   chan models.AuditLog
	conn driver.Conn
	done chan struct{}
}

func newLogger(conn driver.Conn) *Logger {
	l := &Logger{
		ch:   make(chan models.AuditLog, bufferSize),
		conn: conn,
		done: make(chan struct{}),
	}
	go l.run()
	return l
}

// Log sends an audit event to the background writer. Non-blocking.
func (l *Logger) Log(event models.AuditLog) {
	if event.ID == uuid.Nil {
		event.ID = uuid.New()
	}
	if event.CreatedAt.IsZero() {
		event.CreatedAt = time.Now()
	}

	select {
	case l.ch <- event:
	default:
		log.Printf("WARN: audit log channel full, dropping event %s", event.Action)
	}
}

// Close drains the channel and flushes remaining events.
func (l *Logger) Close() {
	close(l.ch)
	<-l.done
}

func (l *Logger) run() {
	defer close(l.done)

	batch := make([]models.AuditLog, 0, batchSize)
	ticker := time.NewTicker(flushInterval)
	defer ticker.Stop()

	for {
		select {
		case event, ok := <-l.ch:
			if !ok {
				if len(batch) > 0 {
					l.flush(batch)
				}
				return
			}
			batch = append(batch, event)
			if len(batch) >= batchSize {
				l.flush(batch)
				batch = batch[:0]
			}
		case <-ticker.C:
			if len(batch) > 0 {
				l.flush(batch)
				batch = batch[:0]
			}
		}
	}
}

func (l *Logger) flush(batch []models.AuditLog) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	b, err := l.conn.PrepareBatch(ctx, "INSERT INTO audit_logs (id, event_id, booking_id, user_id, action, reason, seats, created_at)")
	if err != nil {
		log.Printf("WARN: audit flush prepare: %v", err)
		return
	}

	for _, e := range batch {
		if err := b.Append(e.ID, e.EventID, e.BookingID, e.UserID, e.Action, e.Reason, e.Seats, e.CreatedAt); err != nil {
			log.Printf("WARN: audit flush append: %v", err)
			return
		}
	}

	if err := b.Send(); err != nil {
		log.Printf("WARN: audit flush send: %v", err)
	}
}
