-- name: OwnerExists :one
SELECT EXISTS (SELECT 1 FROM users);

-- name: CreateOwner :one
INSERT INTO users (email, password_hash, display_name, timezone)
VALUES ($1, $2, $3, $4) RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE lower(email) = lower(sqlc.arg(email));

-- name: UpdateProfile :exec
UPDATE users SET display_name = $2, timezone = $3, day_starts_at = $4, updated_at = now() WHERE id = $1;

-- name: UpdatePassword :exec
UPDATE users SET password_hash = $2, updated_at = now() WHERE id = $1;

-- name: CreateSession :exec
INSERT INTO sessions (token_hash, user_id, expires_at, user_agent) VALUES ($1, $2, $3, $4);

-- name: GetSessionUser :one
SELECT sqlc.embed(users), s.last_seen_at, s.created_at AS session_created_at
FROM sessions s JOIN users ON users.id = s.user_id
WHERE s.token_hash = $1 AND s.expires_at > now();

-- name: TouchSession :exec
UPDATE sessions SET last_seen_at = now(), expires_at = $2 WHERE token_hash = $1;

-- name: DeleteSession :exec
DELETE FROM sessions WHERE token_hash = $1;

-- name: DeleteOtherSessions :execrows
DELETE FROM sessions WHERE user_id = $1 AND token_hash <> $2;

-- name: DeleteAllSessions :exec
DELETE FROM sessions WHERE user_id = $1;

-- name: DeleteExpiredSessions :exec
DELETE FROM sessions WHERE expires_at <= now();

-- name: CountSessions :one
SELECT count(*) FROM sessions WHERE user_id = $1 AND expires_at > now();

-- name: GetBlockedUntil :one
SELECT coalesce(max(blocked_until), '-infinity'::timestamptz)::timestamptz > now() AS blocked
FROM login_throttle WHERE key = ANY(sqlc.arg(keys)::text[]);

-- name: RecordLoginFailure :exec
INSERT INTO login_throttle AS t (key, window_start, failures) VALUES (sqlc.arg(key), now(), 1)
ON CONFLICT (key) DO UPDATE SET
  failures      = CASE WHEN t.window_start < now() - interval '15 minutes' THEN 1 ELSE t.failures + 1 END,
  window_start  = CASE WHEN t.window_start < now() - interval '15 minutes' THEN now() ELSE t.window_start END,
  blocked_until = CASE WHEN t.window_start >= now() - interval '15 minutes'
                        AND t.failures + 1 >= sqlc.arg(max_failures)::int
                       THEN now() + interval '15 minutes' ELSE t.blocked_until END;

-- name: ClearLoginFailures :exec
DELETE FROM login_throttle WHERE key = ANY(sqlc.arg(keys)::text[]) OR window_start < now() - interval '1 day';

-- name: InsertAuthEvent :exec
INSERT INTO auth_events (user_id, event) VALUES ($1, $2);
