-- name: GetOwner :one
SELECT * FROM users;

-- name: UpdateProfile :exec
UPDATE users SET display_name = $2, timezone = $3, day_starts_at = $4, updated_at = now() WHERE id = $1;
