-- Initialize PostgreSQL database tables for event booking system

-- Create events table
CREATE TABLE IF NOT EXISTS events (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            TEXT NOT NULL,
    description     TEXT NOT NULL DEFAULT '',
    venue           TEXT NOT NULL DEFAULT '',
    event_date      TIMESTAMPTZ NOT NULL,
    rows            INT NOT NULL CHECK (rows > 0 AND rows <= 26),
    seats_per_row   INT NOT NULL CHECK (seats_per_row > 0),
    total_capacity  INT NOT NULL CHECK (total_capacity > 0),
    booked_count    INT NOT NULL DEFAULT 0 CHECK (booked_count >= 0),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT capacity_not_exceeded CHECK (booked_count <= total_capacity)
);

CREATE INDEX IF NOT EXISTS idx_events_event_date ON events (event_date);

-- Create bookings table
CREATE TABLE IF NOT EXISTS bookings (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id        UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    user_id         TEXT NOT NULL,
    seats           TEXT[] NOT NULL,
    booked_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    cancelled_at    TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_bookings_event_id ON bookings (event_id);
CREATE INDEX IF NOT EXISTS idx_bookings_user_id ON bookings (user_id);

-- Create event seats table
CREATE TABLE IF NOT EXISTS event_seats (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id        UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    seat_label      TEXT NOT NULL,
    status          TEXT NOT NULL DEFAULT 'available' CHECK (status IN ('available', 'booked')),
    booking_id      UUID REFERENCES bookings(id) ON DELETE SET NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(event_id, seat_label)
);

CREATE INDEX IF NOT EXISTS idx_event_seats_event_id ON event_seats (event_id);
CREATE INDEX IF NOT EXISTS idx_event_seats_status ON event_seats (status);
