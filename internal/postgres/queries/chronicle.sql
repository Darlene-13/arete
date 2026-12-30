-- name: ActivityByDay :many
SELECT day::date AS day, source::text AS source, count(*) AS total FROM chronicle
WHERE user_id = sqlc.arg(user_id) AND day >= sqlc.arg(from_day)::date AND day < sqlc.arg(to_day)::date
GROUP BY 1, 2 ORDER BY 1, 2;

-- name: InsertEvent :exec
INSERT INTO events (id, day, starts_at, ends_at, details) VALUES ($1, $2, $3, $4, $5);

-- name: UpdateEvent :exec
UPDATE events SET day = $2, starts_at = $3, ends_at = $4, details = $5 WHERE id = $1;

-- name: GetEvent :one
SELECT e.id, e.title, e.version, v.day, v.starts_at, v.ends_at, v.details
FROM events v JOIN entities e ON e.id = v.id WHERE e.id = $1 AND e.user_id = $2 AND e.deleted_at IS NULL;

-- name: ListEvents :many
SELECT e.id, e.title, v.day, v.starts_at, v.ends_at, v.details FROM events v JOIN entities e ON e.id = v.id
WHERE e.user_id = sqlc.arg(user_id) AND e.deleted_at IS NULL AND v.day >= sqlc.arg(from_day)::date AND v.day < sqlc.arg(to_day)::date
ORDER BY v.day, v.starts_at NULLS FIRST, e.created_at;

-- name: ListDayRatings :many
SELECT dimension, score FROM day_ratings WHERE user_id = $1 AND day = $2;

-- name: SetDayRating :exec
INSERT INTO day_ratings (user_id, day, dimension, score) VALUES ($1, $2, $3, $4)
ON CONFLICT (user_id, day, dimension) DO UPDATE SET score = excluded.score;

-- name: ClearDayRating :exec
DELETE FROM day_ratings WHERE user_id = $1 AND day = $2 AND dimension = $3;

-- name: DayTasks :many
SELECT id, title, completed_at FROM tasks
WHERE user_id = sqlc.arg(user_id) AND completed_at >= sqlc.arg(day_start)::timestamptz AND completed_at < sqlc.arg(day_end)::timestamptz ORDER BY completed_at;

-- name: DayHabits :many
SELECT h.id, h.name FROM habit_entries he JOIN habits h ON h.id = he.habit_id WHERE h.user_id = $1 AND he.day = $2 ORDER BY h.name;

-- name: DayReading :many
SELECT r.id, r.end_page, r.minutes, e.id AS book_id, e.title FROM reading_sessions r JOIN entities e ON e.id = r.book_id
WHERE e.user_id = $1 AND e.deleted_at IS NULL AND r.day = $2 ORDER BY r.id;

-- name: DayStudy :many
SELECT s.id, s.minutes, s.activity, s.notes, e.id AS topic_id, e.title, t.path_id FROM study_sessions s
JOIN topics t ON t.id = s.topic_id JOIN entities e ON e.id = t.id
WHERE e.user_id = $1 AND e.deleted_at IS NULL AND s.day = $2 ORDER BY s.id;
