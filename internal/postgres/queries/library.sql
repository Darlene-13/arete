-- name: InsertBook :exec
INSERT INTO books (id, author, category, status, page_count, started_day, completed_day, rating, why, aims) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: UpdateBook :exec
UPDATE books SET author = $2, category = $3, status = $4, page_count = $5, started_day = $6, completed_day = $7, rating = $8, why = $9, aims = $10 WHERE id = $1;

-- name: GetBook :one
SELECT e.id, e.title, e.version, e.created_at, e.updated_at, b.author, b.category, b.status, b.page_count, b.started_day, b.completed_day, b.rating, b.why, b.aims,
  coalesce((SELECT r.end_page FROM reading_sessions r WHERE r.book_id = b.id AND r.end_page IS NOT NULL ORDER BY r.day DESC, r.id DESC LIMIT 1), 0)::int AS current_page
FROM books b JOIN entities e ON e.id = b.id WHERE e.id = $1 AND e.user_id = $2 AND e.deleted_at IS NULL;

-- name: ListBooks :many
SELECT e.id, e.title, b.author, b.category, b.status, b.page_count, b.rating, b.completed_day,
  coalesce((SELECT r.end_page FROM reading_sessions r WHERE r.book_id = b.id AND r.end_page IS NOT NULL ORDER BY r.day DESC, r.id DESC LIMIT 1), 0)::int AS current_page
FROM books b JOIN entities e ON e.id = b.id
WHERE e.user_id = sqlc.arg(user_id) AND e.deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR b.status = sqlc.narg(status))
  AND (sqlc.narg(category)::text IS NULL OR b.category = sqlc.narg(category))
ORDER BY array_position(ARRAY['reading','want_to_read','paused','completed','abandoned'], b.status), b.completed_day DESC NULLS LAST, lower(e.title);

-- name: ListBookCategories :many
SELECT DISTINCT b.category FROM books b JOIN entities e ON e.id = b.id WHERE e.user_id = $1 AND e.deleted_at IS NULL ORDER BY 1;

-- name: InsertReadingSession :execrows
INSERT INTO reading_sessions (book_id, day, end_page, minutes)
SELECT e.id, sqlc.arg(day), sqlc.narg(end_page), sqlc.narg(minutes) FROM entities e
WHERE e.id = sqlc.arg(book_id) AND e.user_id = sqlc.arg(user_id) AND e.kind = 'book' AND e.deleted_at IS NULL;

-- name: StartBookIfWaiting :exec
UPDATE books SET status = 'reading', started_day = coalesce(started_day, $2) WHERE id = $1 AND status IN ('want_to_read','paused');

-- name: ListReadingSessions :many
SELECT r.* FROM reading_sessions r JOIN entities e ON e.id = r.book_id WHERE r.book_id = $1 AND e.user_id = $2 ORDER BY r.day DESC, r.id DESC;

-- name: DeleteReadingSession :one
DELETE FROM reading_sessions r USING entities e WHERE e.id = r.book_id AND r.id = $1 AND e.user_id = $2 RETURNING r.book_id;
