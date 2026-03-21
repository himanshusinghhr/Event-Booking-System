-- event_seats tracks every individual seat for every event.
-- Pre-populated when an event is created (e.g. 10 rows x 10 seats = 100 rows).
-- This is the source of truth for which seats are available vs booked.
CREATE TABLE event_seats (
    event_id    UUID NOT NULL REFERENCES events(id),
    seat_label  TEXT NOT NULL,            -- e.g. 'A1', 'B5', 'J10'
    status      TEXT NOT NULL DEFAULT 'available' CHECK (status IN ('available', 'booked')),
    booking_id  UUID REFERENCES bookings(id),
    PRIMARY KEY (event_id, seat_label)
);

CREATE INDEX idx_event_seats_status ON event_seats (event_id, status);
