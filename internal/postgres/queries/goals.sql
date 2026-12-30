-- name: InsertGoal :exec
INSERT INTO goals (id, description, target_day) VALUES ($1, $2, $3);

-- name: UpdateGoal :exec
UPDATE goals SET description = $2, target_day = $3, status = sqlc.arg(status),
  closed_at = CASE WHEN sqlc.arg(status) IN ('achieved','released') THEN coalesce(closed_at, now()) END
WHERE id = $1;

-- name: GetGoal :one
SELECT e.id, e.title, e.version, e.created_at, e.updated_at, g.description, g.status, g.target_day, g.closed_at
FROM goals g JOIN entities e ON e.id = g.id WHERE e.id = $1 AND e.user_id = $2 AND e.deleted_at IS NULL;

-- name: ListGoals :many
SELECT e.id, e.title, g.status, g.target_day, g.closed_at,
  (SELECT count(*) FROM milestones m WHERE m.goal_id = g.id) AS milestones,
  (SELECT count(*) FROM milestones m WHERE m.goal_id = g.id AND m.reached_at IS NOT NULL) AS milestones_reached,
  (SELECT count(*) FROM tasks t WHERE t.goal_id = g.id AND t.completed_at IS NULL) AS open_tasks
FROM goals g JOIN entities e ON e.id = g.id
WHERE e.user_id = sqlc.arg(user_id) AND e.deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR g.status = sqlc.narg(status))
ORDER BY array_position(ARRAY['active','paused','achieved','released'], g.status), g.target_day NULLS LAST, e.created_at;

-- name: ListMilestones :many
SELECT m.* FROM milestones m JOIN entities e ON e.id = m.goal_id WHERE m.goal_id = $1 AND e.user_id = $2 ORDER BY m.position;

-- name: AddMilestone :execrows
INSERT INTO milestones (goal_id, title, due_day, position)
SELECT e.id, sqlc.arg(title), sqlc.narg(due_day), (SELECT coalesce(max(position), 0) + 1 FROM milestones WHERE goal_id = e.id)
FROM entities e WHERE e.id = sqlc.arg(goal_id) AND e.user_id = sqlc.arg(user_id) AND e.kind = 'goal' AND e.deleted_at IS NULL;

-- name: ToggleMilestone :one
UPDATE milestones m SET reached_at = CASE WHEN m.reached_at IS NULL THEN now() END
FROM entities e WHERE e.id = m.goal_id AND m.id = $1 AND e.user_id = $2 RETURNING m.goal_id;

-- name: DeleteMilestone :one
DELETE FROM milestones m USING entities e WHERE e.id = m.goal_id AND m.id = $1 AND e.user_id = $2 RETURNING m.goal_id;

-- name: InsertTask :execrows
INSERT INTO tasks (user_id, goal_id, title, due_day, priority_day)
SELECT sqlc.arg(user_id), sqlc.narg(goal_id), sqlc.arg(title), sqlc.narg(due_day), sqlc.narg(priority_day)
WHERE sqlc.narg(goal_id)::uuid IS NULL OR EXISTS
  (SELECT 1 FROM entities e WHERE e.id = sqlc.narg(goal_id) AND e.user_id = sqlc.arg(user_id) AND e.kind = 'goal' AND e.deleted_at IS NULL);

-- name: GetTask :one
SELECT * FROM tasks WHERE id = $1 AND user_id = $2;

-- name: UpdateTask :execrows
UPDATE tasks t SET title = sqlc.arg(title), due_day = sqlc.narg(due_day), goal_id = sqlc.narg(goal_id)
WHERE t.id = sqlc.arg(id) AND t.user_id = sqlc.arg(user_id) AND (sqlc.narg(goal_id)::uuid IS NULL OR EXISTS
  (SELECT 1 FROM entities e WHERE e.id = sqlc.narg(goal_id) AND e.user_id = sqlc.arg(user_id) AND e.kind = 'goal'));

-- name: SetTaskDone :execrows
UPDATE tasks SET completed_at = CASE WHEN sqlc.arg(done)::bool THEN coalesce(completed_at, now()) END
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id);

-- name: SetTaskPriority :execrows
UPDATE tasks SET priority_day = sqlc.narg(priority_day) WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id);

-- name: DeleteTask :execrows
DELETE FROM tasks WHERE id = $1 AND user_id = $2;

-- name: ListOpenTasks :many
SELECT t.*, e.title AS goal_title FROM tasks t LEFT JOIN entities e ON e.id = t.goal_id AND e.deleted_at IS NULL
WHERE t.user_id = sqlc.arg(user_id) AND t.completed_at IS NULL
  AND (sqlc.narg(goal_id)::uuid IS NULL OR t.goal_id = sqlc.narg(goal_id))
ORDER BY t.due_day NULLS LAST, t.created_at;

-- name: ListDoneTasks :many
SELECT t.*, e.title AS goal_title FROM tasks t LEFT JOIN entities e ON e.id = t.goal_id AND e.deleted_at IS NULL
WHERE t.user_id = sqlc.arg(user_id) AND t.completed_at IS NOT NULL
  AND (sqlc.narg(goal_id)::uuid IS NULL OR t.goal_id = sqlc.narg(goal_id))
ORDER BY t.completed_at DESC LIMIT 50;

-- name: ListTodayTasks :many
SELECT t.*, e.title AS goal_title FROM tasks t LEFT JOIN entities e ON e.id = t.goal_id AND e.deleted_at IS NULL
WHERE t.user_id = sqlc.arg(user_id) AND (
  (t.completed_at IS NULL AND (t.priority_day <= sqlc.arg(today)::date OR t.due_day <= sqlc.arg(today)::date))
  OR (t.completed_at >= sqlc.arg(day_start)::timestamptz))
ORDER BY t.completed_at NULLS FIRST, t.priority_day DESC NULLS LAST, t.due_day NULLS LAST, t.created_at;

-- name: ListDeadlines :many
SELECT 'goal'::text AS source, e.id AS ref, e.title, g.target_day::date AS due_day FROM goals g JOIN entities e ON e.id = g.id
WHERE e.user_id = sqlc.arg(user_id) AND e.deleted_at IS NULL AND g.status = 'active' AND g.target_day BETWEEN sqlc.arg(from_day)::date AND sqlc.arg(to_day)::date
UNION ALL
SELECT 'milestone', e.id, m.title, m.due_day::date FROM milestones m JOIN goals g ON g.id = m.goal_id JOIN entities e ON e.id = g.id
WHERE e.user_id = sqlc.arg(user_id) AND e.deleted_at IS NULL AND g.status = 'active' AND m.reached_at IS NULL AND m.due_day BETWEEN sqlc.arg(from_day)::date AND sqlc.arg(to_day)::date
UNION ALL
SELECT 'task', t.id, t.title, t.due_day::date FROM tasks t
WHERE t.user_id = sqlc.arg(user_id) AND t.completed_at IS NULL AND t.due_day > sqlc.arg(from_day)::date AND t.due_day <= sqlc.arg(to_day)::date
UNION ALL
SELECT e.kind, e.id, e.title, (r.data->>'deadline')::date FROM global_records r JOIN entities e ON e.id = r.id
WHERE e.user_id = sqlc.arg(user_id) AND e.deleted_at IS NULL AND coalesce(r.data->>'status', '') NOT IN ('submitted','interview','awarded','rejected','not_pursuing')
  AND coalesce(r.data->>'eligibility', '') <> 'ineligible'
  AND (r.data->>'deadline')::date BETWEEN sqlc.arg(from_day)::date AND sqlc.arg(to_day)::date
UNION ALL
SELECT e.kind, e.id, r.data->>'next_action', (r.data->>'next_action_day')::date FROM global_records r JOIN entities e ON e.id = r.id
WHERE e.user_id = sqlc.arg(user_id) AND e.deleted_at IS NULL AND r.data ? 'next_action'
  AND (r.data->>'next_action_day')::date BETWEEN sqlc.arg(from_day)::date AND sqlc.arg(to_day)::date
ORDER BY due_day, title;

-- name: InsertHabit :execrows
INSERT INTO habits (user_id, name, started_day, goal_id)
SELECT sqlc.arg(user_id), sqlc.arg(name), sqlc.arg(started_day), sqlc.narg(goal_id)
WHERE sqlc.narg(goal_id)::uuid IS NULL OR EXISTS
  (SELECT 1 FROM entities e WHERE e.id = sqlc.narg(goal_id) AND e.user_id = sqlc.arg(user_id) AND e.kind = 'goal' AND e.deleted_at IS NULL);

-- name: ListHabits :many
SELECT h.*, e.title AS goal_title FROM habits h LEFT JOIN entities e ON e.id = h.goal_id AND e.deleted_at IS NULL
WHERE h.user_id = $1 ORDER BY h.archived_at NULLS FIRST, h.started_day, h.name;

-- name: ListHabitEntries :many
SELECT he.habit_id, he.day FROM habit_entries he JOIN habits h ON h.id = he.habit_id
WHERE h.user_id = $1 AND he.day BETWEEN sqlc.arg(from_day)::date AND sqlc.arg(to_day)::date;

-- name: MarkHabit :execrows
INSERT INTO habit_entries (habit_id, day)
SELECT h.id, sqlc.arg(day) FROM habits h WHERE h.id = sqlc.arg(habit_id) AND h.user_id = sqlc.arg(user_id)
ON CONFLICT DO NOTHING;

-- name: UnmarkHabit :execrows
DELETE FROM habit_entries he USING habits h
WHERE h.id = he.habit_id AND he.habit_id = $1 AND he.day = $2 AND h.user_id = $3;

-- name: RenameHabit :execrows
UPDATE habits SET name = $3 WHERE id = $1 AND user_id = $2;

-- name: SetHabitArchived :execrows
UPDATE habits SET archived_at = CASE WHEN sqlc.arg(archived)::bool THEN now() END WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id);

-- name: DeleteHabit :execrows
DELETE FROM habits WHERE id = $1 AND user_id = $2;
