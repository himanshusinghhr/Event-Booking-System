# Event Booking System

A concurrent event booking system inspired by BookMyShow's architecture patterns. Built with Go, PostgreSQL, Redis, and ClickHouse.

## Architecture

```
Request Flow:
User -> HTTP API (Gorilla Mux) -> BookingService -> Redis Lock (SetNX) -> PostgreSQL (atomic tx) -> ClickHouse (async audit)

Traffic Funnel:
Requests -> Redis dedup lock -> PostgreSQL capacity check -> Confirmed booking
  100%         reject dupes          reject overflow           ~success
```

### Key Patterns
- **Redis SetNX locks** (8-min TTL): Prevents duplicate concurrent booking requests per user+event
- **PostgreSQL CHECK constraint**: `booked_count <= total_capacity` — database-level guarantee
- **Atomic UPDATE**: `WHERE booked_count + spots <= total_capacity` — row-level lock under concurrency
- **Async audit logging**: Fire-and-forget to ClickHouse via buffered channel (batch insert every 2s or 100 events)
- **Manual DI containers**: Lazy singleton pattern with mutex (from crm-backend-api)

## Quick Start

```bash
# Start everything (PostgreSQL, Redis, ClickHouse, migrations, API)
docker-compose up --build

# API is available at http://localhost:8080
```

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/healthz` | Health check |
| POST | `/api/v1/events` | Create an event |
| GET | `/api/v1/events` | List events (`?page=1&limit=20`) |
| GET | `/api/v1/events/{id}` | Get event details |
| POST | `/api/v1/events/{id}/book` | Book spots |
| GET | `/api/v1/bookings/{id}` | Get booking details |
| GET | `/api/v1/bookings` | List bookings (`?user_id=...` or `?event_id=...`) |
| POST | `/api/v1/bookings/{id}/cancel` | Cancel a booking |

## Usage Examples

```bash
# Create an event with capacity 5
curl -X POST http://localhost:8080/api/v1/events \
  -H "Content-Type: application/json" \
  -d '{"name":"Go Conference","venue":"Main Hall","event_date":"2026-06-15T10:00:00Z","total_capacity":5}'

# Book 1 spot (use the event ID from above)
curl -X POST http://localhost:8080/api/v1/events/{EVENT_ID}/book \
  -H "Content-Type: application/json" \
  -d '{"user_id":"user-1","spots":1}'

# Cancel a booking
curl -X POST http://localhost:8080/api/v1/bookings/{BOOKING_ID}/cancel

# Check remaining capacity
curl http://localhost:8080/api/v1/events/{EVENT_ID}

# View audit logs (via ClickHouse HTTP interface)
curl "http://localhost:8123/?query=SELECT+*+FROM+audit_logs+FORMAT+JSON"
```

## Concurrency Test

```bash
# Book 20 users concurrently for an event with capacity 5
# Only 5 should succeed, 15 should get "capacity exceeded"
for i in $(seq 1 20); do
  curl -s -X POST http://localhost:8080/api/v1/events/{EVENT_ID}/book \
    -H "Content-Type: application/json" \
    -d "{\"user_id\":\"user-$i\",\"spots\":1}" &
done
wait
```

## Tech Stack

| Component | Technology | Purpose |
|-----------|-----------|---------|
| API | Go + Gorilla Mux | HTTP REST endpoints |
| Database | PostgreSQL 16 | Source of truth for events + bookings |
| Cache/Lock | Redis 7 | Distributed locks (SetNX) + capacity cache |
| Audit | ClickHouse 24 | Async audit log storage |
| DI | Manual containers | Lazy singleton pattern (crm-backend-api style) |

## Assumptions

1. **User identity**: `user_id` is passed in the request body. No authentication middleware — in production this would come from a JWT/session.
2. **Single spot default**: If `spots` is not provided, defaults to 1.
3. **Audit is best-effort**: If ClickHouse is slow or the channel is full, audit events are dropped (logged as warning). This keeps the booking hot path fast.
4. **No payment flow**: Bookings are confirmed immediately. In a real system (like BookMyShow), there would be a Kafka queue between seat hold and payment confirmation.
5. **Event creation is unauthenticated**: In production, POST /events would require admin privileges.

## Project Structure

```
backend/
├── cmd/api/           # HTTP server, handlers, DI root
├── internal/
│   ├── models/        # Domain models (Event, Booking, AuditLog)
│   ├── repository/    # PostgreSQL data access
│   ├── cache/         # Redis locks + event capacity cache
│   ├── audit/         # ClickHouse async logger
│   └── booking/       # Core booking service (orchestrator)
├── migrations/        # PostgreSQL + ClickHouse schemas
├── docker-compose.yaml
├── Dockerfile
└── Makefile
```

## Local Development (without Docker)

```bash
# Prerequisites: PostgreSQL, Redis, ClickHouse running locally

# Run migrations
migrate -path migrations -database "postgres://booking:booking123@localhost:5432/event_booking?sslmode=disable" up
clickhouse-client --multiquery < migrations/003_clickhouse_audit.up.sql

# Build and run
make run
```

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `HTTP_ADDR` | `:8080` | HTTP listen address |
| `PG_CONN_STR` | `postgres://booking:booking123@localhost:5432/event_booking?sslmode=disable` | PostgreSQL connection string |
| `REDIS_ADDR` | `localhost:6379` | Redis address |
| `CLICKHOUSE_ADDR` | `localhost:9000` | ClickHouse native protocol address |
