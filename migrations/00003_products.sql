-- +goose Up
CREATE TABLE categories (
    id   bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text   NOT NULL UNIQUE CHECK (btrim(name) <> '' AND char_length(name) <= 100)
);

INSERT INTO categories (name)
VALUES
    ('Dairy'),
    ('Meat and fish'),
    ('Vegetables and fruits'),
    ('Ready-to-eat meals'),
    ('Beverages'),
    ('Other');

CREATE TABLE products (
    id                       uuid        NOT NULL,
    user_id                  uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    category_id              bigint      NOT NULL REFERENCES categories (id),
    name                     text        NOT NULL CHECK (btrim(name) <> '' AND char_length(name) <= 200),
    description              text        CHECK (char_length(description) <= 2000),
    quantity                 text        CHECK (char_length(quantity) <= 100),
    image_key                text,
    manufactured_at          date,
    expires_at               date        NOT NULL,
    opened_at                date,
    shelf_life_after_opening integer     CHECK (shelf_life_after_opening BETWEEN 1 AND 3650),
    version                  integer     NOT NULL DEFAULT 1 CHECK (version > 0),
    created_at               timestamptz NOT NULL DEFAULT now(),
    updated_at               timestamptz NOT NULL DEFAULT now(),

    effective_expires_at date GENERATED ALWAYS AS (
        CASE
            WHEN opened_at IS NOT NULL AND shelf_life_after_opening IS NOT NULL
                THEN LEAST(expires_at, opened_at + shelf_life_after_opening)
            ELSE expires_at
            END
    ) STORED,

    PRIMARY KEY (user_id, id),
    CHECK (manufactured_at IS NULL OR manufactured_at <= expires_at),
    CHECK (opened_at IS NULL OR manufactured_at IS NULL OR opened_at >= manufactured_at)
);

-- Список продуктов пользователя по сроку и запрос уведомлений.
CREATE INDEX products_user_expiry_idx ON products (user_id, effective_expires_at, id);

-- +goose Down
DROP TABLE IF EXISTS products;
DROP TABLE IF EXISTS categories;