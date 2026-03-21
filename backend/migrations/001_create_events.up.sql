CREATE TABLE events (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            TEXT NOT NULL,
    description     TEXT NOT NULL DEFAULT '',
    venue           TEXT NOT NULL DEFAULT '',
    event_date      TIMESTAMPTZ NOT NULL,
    rows            INT NOT NULL CHECK (rows > 0 AND rows <= 26),       -- A through Z
    seats_per_row   INT NOT NULL CHECK (seats_per_row > 0),
    total_capacity  INT NOT NULL CHECK (total_capacity > 0),             -- rows * seats_per_row
    booked_count    INT NOT NULL DEFAULT 0 CHECK (booked_count >= 0),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT capacity_not_exceeded CHECK (booked_count <= total_capacity)
);

CREATE INDEX idx_events_event_date ON events (event_date);
