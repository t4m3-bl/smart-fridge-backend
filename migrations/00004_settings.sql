-- +goose Up
CREATE TABLE settings (
    user_id           uuid    PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    has_notifications boolean NOT NULL DEFAULT true,
    notification_time time    NOT NULL DEFAULT '09:00',
    timezone          text    NOT NULL DEFAULT 'Europe/Moscow'
);

CREATE TABLE indicators (
    id       uuid       PRIMARY KEY,
    user_id  uuid       NOT NULL REFERENCES settings (user_id) ON DELETE CASCADE,
    color    varchar(7) NOT NULL CHECK (color ~ '^#[0-9A-Fa-f]{6}$'),
    max_days integer    CHECK (max_days >= 0),

    CONSTRAINT indicators_user_days_uq  UNIQUE NULLS NOT DISTINCT (user_id, max_days),
    CONSTRAINT indicators_user_color_uq UNIQUE (user_id, color) DEFERRABLE INITIALLY DEFERRED
);

-- +goose Down
DROP TABLE IF EXISTS indicators;
DROP TABLE IF EXISTS settings;