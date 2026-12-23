-- +goose Up
ALTER TABLE mentoring.bookings ADD COLUMN cancelled_at timestamptz;
ALTER TABLE mentoring.bookings ADD COLUMN cancelled_late boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE mentoring.bookings DROP COLUMN cancelled_late;
ALTER TABLE mentoring.bookings DROP COLUMN cancelled_at;
