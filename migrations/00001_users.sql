-- +goose Up
CREATE EXTENSION IF NOT EXISTS citext;

CREATE TABLE users (
    id            uuid        PRIMARY KEY,
    email         citext      NOT NULL UNIQUE,
    password_hash text        CHECK (password_hash <> ''),
    created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE identities (
    user_id          uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    provider         text        NOT NULL CHECK (btrim(provider) <> ''),
    provider_user_id text        NOT NULL CHECK (btrim(provider_user_id) <> ''),
    created_at       timestamptz NOT NULL DEFAULT now(),

    PRIMARY KEY (user_id, provider),
    UNIQUE (provider, provider_user_id)
);

-- +goose Down
DROP TABLE IF EXISTS identities;
DROP TABLE IF EXISTS users;
DROP EXTENSION IF EXISTS citext;