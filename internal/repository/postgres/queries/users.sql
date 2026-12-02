-- name: CreateUser :exec
INSERT INTO users (id, email, password_hash)
VALUES (@id, @email, @password_hash);

-- name: GetUserByID :one
SELECT * FROM users WHERE id = @id;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = @email;

-- name: GetUserByIdentity :one
SELECT *
FROM users
WHERE id = (
    SELECT i.user_id
    FROM identities AS i
    WHERE i.provider = @provider
      AND i.provider_user_id = @provider_user_id
);