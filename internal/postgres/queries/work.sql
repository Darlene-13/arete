-- name: InsertWorkItem :exec
INSERT INTO work_items (user_id, day, what, why, project, pending, done_day) VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: GetWorkItem :one
SELECT * FROM work_items WHERE id = $1 AND user_id = $2;

-- name: UpdateWorkItem :execrows
UPDATE work_items SET day = $3, what = $4, why = $5, project = $6, pending = $7, done_day = $8 WHERE id = $1 AND user_id = $2;

-- name: FinishWorkItem :execrows
UPDATE work_items SET done_day = greatest(day, sqlc.arg(today)::date) WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id) AND done_day IS NULL;

-- name: ReopenWorkItem :execrows
UPDATE work_items SET done_day = NULL WHERE id = $1 AND user_id = $2 AND done_day IS NOT NULL;

-- name: DeleteWorkItem :execrows
DELETE FROM work_items WHERE id = $1 AND user_id = $2;

-- name: ListWorkBetween :many
SELECT * FROM work_items WHERE user_id = sqlc.arg(user_id)
  AND (day BETWEEN sqlc.arg(from_day) AND sqlc.arg(to_day) OR done_day BETWEEN sqlc.arg(from_day) AND sqlc.arg(to_day))
ORDER BY day, created_at;

-- name: ListWorkPending :many
SELECT * FROM work_items WHERE user_id = $1 AND done_day IS NULL ORDER BY day, created_at;

-- name: CountWorkPending :one
SELECT count(*) FROM work_items WHERE user_id = $1 AND done_day IS NULL;

-- name: SearchWork :many
SELECT * FROM work_items WHERE user_id = sqlc.arg(user_id)
  AND strpos(lower(concat_ws(' ', what, why, project, pending)), lower(sqlc.arg(q)::text)) > 0
ORDER BY day DESC, created_at DESC LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(page_offset);

-- name: ListWorkProjects :many
SELECT project FROM work_items WHERE user_id = $1 AND project <> '' GROUP BY project ORDER BY max(day) DESC, project LIMIT 40;
