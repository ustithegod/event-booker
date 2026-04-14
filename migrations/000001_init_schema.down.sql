DROP INDEX IF EXISTS bookings_status_expires_at_idx;
DROP INDEX IF EXISTS bookings_user_id_idx;
DROP INDEX IF EXISTS bookings_event_id_idx;

DROP TABLE IF EXISTS bookings;
DROP TABLE IF EXISTS events;
DROP TABLE IF EXISTS users;
