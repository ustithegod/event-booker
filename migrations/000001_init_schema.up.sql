CREATE TABLE users (
    id UUID PRIMARY KEY,
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    name TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE events (
    id UUID PRIMARY KEY,
    title TEXT NOT NULL,
    date TIMESTAMPTZ NOT NULL,
    total_seats INTEGER NOT NULL,
    available_seats INTEGER NOT NULL,
    booking_ttl_seconds BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    CONSTRAINT events_total_seats_non_negative CHECK (total_seats >= 0),
    CONSTRAINT events_available_seats_non_negative CHECK (available_seats >= 0),
    CONSTRAINT events_available_seats_not_above_total CHECK (available_seats <= total_seats),
    CONSTRAINT events_booking_ttl_positive CHECK (booking_ttl_seconds > 0)
);

CREATE TABLE bookings (
    id UUID PRIMARY KEY,
    event_id UUID NOT NULL REFERENCES events (id) ON DELETE RESTRICT,
    user_id UUID NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    status TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    CONSTRAINT bookings_status_valid CHECK (status IN ('pending', 'confirmed', 'expired'))
);

CREATE INDEX bookings_event_id_idx ON bookings (event_id);
CREATE INDEX bookings_user_id_idx ON bookings (user_id);
CREATE INDEX bookings_status_expires_at_idx ON bookings (status, expires_at);
