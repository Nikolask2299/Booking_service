-- +goose Up
CREATE TYPE role_state AS ENUM (
    'admin',
    'user'
);

CREATE TYPE booking_status AS ENUM (
    'active',
    'cancelled'
);

CREATE TABLE IF NOT EXISTS users (
    "id" UUID PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    "role" role_state NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_users ON users (email, created_at);

CREATE TABLE IF NOT EXISTS passwords (
    "id" UUID PRIMARY KEY,
    "password" VARCHAR(255) NOT NULL,
    FOREIGN KEY (id) REFERENCES users (id)
);

CREATE TABLE IF NOT EXISTS rooms (
    "id" UUID PRIMARY KEY,
    "name" VARCHAR(255) NOT NULL,
    "description" VARCHAR(255),
    capacity INT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_rooms ON rooms ("name", created_at);

CREATE TABLE IF NOT EXISTS schedules (
    "id" UUID PRIMARY KEY,
    room_id UUID NOT NULL UNIQUE,
    days_of_week JSONB NOT NULL,
    start_time TIME NOT NULL,
    end_time TIME NOT NULL,

    FOREIGN KEY (room_id) REFERENCES rooms (id)
);

CREATE INDEX IF NOT EXISTS idx_schedules ON schedules (room_id, start_time);
CREATE INDEX IF NOT EXISTS idx_schedules_days ON schedules USING GIN (days_of_week);

CREATE TABLE IF NOT EXISTS slots (
    "id" UUID PRIMARY KEY,
    room_id UUID NOT NULL,
    "start" TIMESTAMP NOT NULL,
    "end" TIMESTAMP NOT NULL,

    FOREIGN KEY (room_id) REFERENCES rooms (id)
);

CREATE INDEX IF NOT EXISTS idx_slots ON slots (room_id, start);

CREATE TABLE IF NOT EXISTS bookings (
    "id" UUID PRIMARY KEY,
    slot_id UUID NOT NULL,
    user_id UUID NOT NULL,
    "status" booking_status NOT NULL,
    conference_link VARCHAR(255) NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),

    FOREIGN KEY (slot_id) REFERENCES slots (id),
    FOREIGN KEY (user_id) REFERENCES users (id)
);

CREATE INDEX IF NOT EXISTS idx_bookings ON bookings (slot_id, user_id, "status");

-- +goose Down
DROP TABLE IF EXISTS bookings;
DROP TABLE IF EXISTS slots;
DROP TABLE IF EXISTS schedules;
DROP TABLE IF EXISTS rooms;
DROP TABLE IF EXISTS users;

DROP TYPE IF EXISTS booking_status;
DROP TYPE IF EXISTS role_state;

DROP INDEX IF EXISTS idx_bookings;
DROP INDEX IF EXISTS idx_slots;
DROP INDEX IF EXISTS idx_schedules;
DROP INDEX IF EXISTS idx_rooms;
DROP INDEX IF EXISTS idx_users;