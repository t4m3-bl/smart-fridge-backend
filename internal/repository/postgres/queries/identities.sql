-- name: CreateIdentity :exec
INSERT INTO identities (user_id, provider, provider_user_id)
VALUES (@user_id, @provider, @provider_user_id);

-- name: GetIdentitiesByUserID :many
SELECT provider, provider_user_id
FROM identities
WHERE user_id = @user_id
ORDER BY created_at;
