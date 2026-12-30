-- name: InsertTask :one
INSERT INTO tasks (user_id, goal_id, title, notes, due_day, at_minute, priority_day, category_id, starred, repeats, month_day, follows_id)
SELECT sqlc.arg(user_id), sqlc.narg(goal_id), sqlc.arg(title), sqlc.arg(notes), sqlc.narg(due_day), sqlc.narg(at_minute), sqlc.narg(priority_day),
  sqlc.narg(category_id), sqlc.arg(starred), sqlc.arg(repeats), sqlc.narg(month_day), sqlc.narg(follows_id)
WHERE (sqlc.narg(goal_id)::uuid IS NULL OR EXISTS
  (SELECT 1 FROM entities e WHERE e.id = sqlc.narg(goal_id) AND e.user_id = sqlc.arg(user_id) AND e.kind = 'goal' AND e.deleted_at IS NULL))
  AND (sqlc.narg(category_id)::uuid IS NULL OR EXISTS
  (SELECT 1 FROM task_categories c WHERE c.id = sqlc.narg(category_id) AND c.user_id = sqlc.arg(user_id)))
RETURNING id;

-- name: GetTask :one
SELECT t.*, e.title AS goal_title, c.name AS category, c.colour FROM tasks t
LEFT JOIN entities e ON e.id = t.goal_id AND e.deleted_at IS NULL LEFT JOIN task_categories c ON c.id = t.category_id
WHERE t.id = $1 AND t.user_id = $2;

-- name: UpdateTask :execrows
UPDATE tasks t SET title = sqlc.arg(title), notes = sqlc.arg(notes), due_day = sqlc.narg(due_day), at_minute = sqlc.narg(at_minute), goal_id = sqlc.narg(goal_id),
  category_id = sqlc.narg(category_id), starred = sqlc.arg(starred), repeats = sqlc.arg(repeats), month_day = sqlc.narg(month_day),
  priority_day = CASE WHEN sqlc.narg(due_day)::date IS DISTINCT FROM t.due_day THEN NULL ELSE t.priority_day END
WHERE t.id = sqlc.arg(id) AND t.user_id = sqlc.arg(user_id) AND (sqlc.narg(goal_id)::uuid IS NULL OR EXISTS
  (SELECT 1 FROM entities e WHERE e.id = sqlc.narg(goal_id) AND e.user_id = sqlc.arg(user_id) AND e.kind = 'goal'))
  AND (sqlc.narg(category_id)::uuid IS NULL OR EXISTS
  (SELECT 1 FROM task_categories c WHERE c.id = sqlc.narg(category_id) AND c.user_id = sqlc.arg(user_id)));

-- name: FinishTask :one
UPDATE tasks SET completed_at = now() WHERE id = $1 AND user_id = $2 AND completed_at IS NULL RETURNING *;

-- name: ReopenTask :execrows
UPDATE tasks SET completed_at = NULL WHERE id = $1 AND user_id = $2 AND completed_at IS NOT NULL;

-- name: DropFollowingTask :exec
DELETE FROM tasks WHERE follows_id = $1 AND user_id = $2 AND completed_at IS NULL;

-- name: SetTaskPriority :execrows
UPDATE tasks SET priority_day = sqlc.narg(priority_day) WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id);

-- name: MoveTask :execrows
UPDATE tasks SET due_day = sqlc.arg(due_day)::date, priority_day = NULL WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id) AND completed_at IS NULL;

-- name: MoveOverdueTasks :execrows
UPDATE tasks SET due_day = sqlc.arg(today)::date WHERE user_id = sqlc.arg(user_id) AND completed_at IS NULL AND due_day < sqlc.arg(today)::date;

-- name: StarTask :execrows
UPDATE tasks SET starred = NOT starred WHERE id = $1 AND user_id = $2;

-- name: DeleteTask :execrows
DELETE FROM tasks WHERE id = $1 AND user_id = $2;

-- name: ListOpenTasks :many
SELECT t.*, e.title AS goal_title, c.name AS category, c.colour FROM tasks t
LEFT JOIN entities e ON e.id = t.goal_id AND e.deleted_at IS NULL LEFT JOIN task_categories c ON c.id = t.category_id
WHERE t.user_id = sqlc.arg(user_id) AND t.completed_at IS NULL
  AND (sqlc.narg(goal_id)::uuid IS NULL OR t.goal_id = sqlc.narg(goal_id))
  AND (sqlc.narg(category_id)::uuid IS NULL OR t.category_id = sqlc.narg(category_id))
ORDER BY t.due_day NULLS LAST, t.at_minute NULLS LAST, t.starred DESC, t.created_at;

-- name: ListDoneTasks :many
SELECT t.*, e.title AS goal_title, c.name AS category, c.colour FROM tasks t
LEFT JOIN entities e ON e.id = t.goal_id AND e.deleted_at IS NULL LEFT JOIN task_categories c ON c.id = t.category_id
WHERE t.user_id = sqlc.arg(user_id) AND t.completed_at IS NOT NULL
  AND (sqlc.narg(goal_id)::uuid IS NULL OR t.goal_id = sqlc.narg(goal_id))
  AND (sqlc.narg(category_id)::uuid IS NULL OR t.category_id = sqlc.narg(category_id))
  AND (sqlc.narg(since)::timestamptz IS NULL OR t.completed_at >= sqlc.narg(since))
  AND (sqlc.narg(q)::text IS NULL OR strpos(lower(t.title || ' ' || t.notes), lower(sqlc.narg(q))) > 0)
ORDER BY t.completed_at DESC, t.id DESC LIMIT sqlc.arg(page_size)::int OFFSET sqlc.arg(page_start)::int;

-- name: ListTodayTasks :many
SELECT t.*, e.title AS goal_title, c.name AS category, c.colour FROM tasks t
LEFT JOIN entities e ON e.id = t.goal_id AND e.deleted_at IS NULL LEFT JOIN task_categories c ON c.id = t.category_id
WHERE t.user_id = sqlc.arg(user_id) AND (
  (t.completed_at IS NULL AND (t.priority_day <= sqlc.arg(today)::date OR t.due_day <= sqlc.arg(today)::date))
  OR (t.completed_at >= sqlc.arg(day_start)::timestamptz))
ORDER BY t.completed_at NULLS FIRST, t.at_minute NULLS LAST, t.starred DESC, t.priority_day DESC NULLS LAST, t.due_day NULLS LAST, t.created_at;

-- name: ListTaskCategories :many
SELECT c.*, (SELECT count(*) FROM tasks t WHERE t.category_id = c.id AND t.completed_at IS NULL) AS open_tasks
FROM task_categories c WHERE c.user_id = $1 ORDER BY c.created_at, c.id;

-- name: AddTaskCategory :one
INSERT INTO task_categories (user_id, name, colour)
SELECT sqlc.arg(user_id), sqlc.arg(name), (SELECT count(*) % 6 FROM task_categories WHERE user_id = sqlc.arg(user_id))
ON CONFLICT (user_id, lower(name)) DO UPDATE SET name = task_categories.name RETURNING id;

-- name: UpdateTaskCategory :execrows
UPDATE task_categories SET name = $3, colour = $4 WHERE id = $1 AND user_id = $2;

-- name: DeleteTaskCategory :execrows
DELETE FROM task_categories WHERE id = $1 AND user_id = $2;
