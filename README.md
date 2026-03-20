# Event-Booking-System

## What this project does
A small event booking system with limited capacity:
- `POST /api/events/:eventId/book` holds 1 spot with Redis + TTL and persists a booking in PostgreSQL.
- `POST /api/bookings/:bookingId/cancel` cancels a booking and returns the spot to capacity.
- An expiry worker auto-releases expired holds back to capacity.
- Every booking-changing operation (book/cancel/expiry release) is written to an `audit_logs` table.

## Assumptions (demo mode)
- Authentication is simplified: the backend reads the user id from the `x-user-id` request header.
- There is no seat-level selection; “capacity” is modeled as “N total spots”.
- No payments are implemented; “hold expires” simulates the payment window.
- Redis hold TTL is `600s` (10 minutes).

## Run with one command
From the repo root:

```bash
docker compose up --build
```

Then open the UI:
- `http://localhost:5173`

API health:
- `GET http://localhost:8080/api/health`

## Quick manual test (curl)
First book with a demo user:

```bash
curl -s -X POST http://localhost:8080/api/events/00000000-0000-0000-0000-000000000001/book \
  -H 'content-type: application/json' \
  -H 'x-user-id: u1' \
  | jq
```

List events:

```bash
curl -s http://localhost:8080/api/events | jq
```

List my bookings:

```bash
curl -s -H 'x-user-id: u1' http://localhost:8080/api/me/bookings | jq
```

## Notes on concurrency
- Redis is the “remaining capacity” counter (`event:{eventId}:available`).
- Booking uses an atomic Lua script to decrement the counter only when capacity is available, and creates a per-booking hold key with TTL.
- Cancel/expiry uses an atomic Lua script to increment the Redis counter exactly once per booking using a Redis “release marker” key.
- Database updates are guarded with conditional updates (`booked_count < capacity` / `booked_count > 0`) so `booked_count` never exceeds capacity even if Redis and DB drift.

## Audit logging
All booking-changing operations write rows into `audit_logs` with:
- `operation_type` (`BOOK`, `CANCEL`, `EXPIRE_RELEASE`)
- `event_id`, `booking_id`, `user_id`
- `outcome` (`SUCCESS` or `FAILURE`)
- `created_at` timestamp

