CREATE TABLE IF NOT EXISTS audit_logs (
    id         UUID DEFAULT generateUUIDv4(),
    event_id   String,
    booking_id String,
    user_id    String,
    action     String,
    reason     String DEFAULT '',
    seats      String DEFAULT '',
    created_at DateTime64(3) DEFAULT now64(3)
) ENGINE = MergeTree()
ORDER BY (event_id, created_at);
