-- name: SaveFocusSession :exec
INSERT INTO focus_sessions (id, user_id, task_id, label, day, started_at, seconds)
VALUES (sqlc.arg(id), sqlc.arg(user_id), (SELECT t.id FROM tasks t WHERE t.id = sqlc.narg(task_id) AND t.user_id = sqlc.arg(user_id)),
  sqlc.arg(label), sqlc.arg(day), sqlc.arg(started_at), sqlc.arg(seconds))
ON CONFLICT (id) DO NOTHING;

-- name: ListFocusDays :many
SELECT day, sum(seconds)::int AS seconds, count(*)::int AS sessions FROM focus_sessions
WHERE user_id = $1 AND day >= $2 GROUP BY day ORDER BY day;

-- name: FocusSecondsOn :one
SELECT coalesce(sum(seconds), 0)::int FROM focus_sessions WHERE user_id = $1 AND day = $2;

-- name: ListFocusLabels :many
SELECT max(label)::text AS label, sum(seconds)::int AS seconds, count(*)::int AS sessions FROM focus_sessions
WHERE user_id = $1 AND day >= $2 GROUP BY lower(label) ORDER BY sum(seconds) DESC, lower(max(label)) LIMIT 8;

-- name: ListFocusSessions :many
SELECT id, label, day, started_at, seconds FROM focus_sessions WHERE user_id = $1 ORDER BY started_at DESC LIMIT 20;

-- name: DeleteFocusSession :execrows
DELETE FROM focus_sessions WHERE id = $1 AND user_id = $2;
