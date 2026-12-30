-- name: InsertPath :exec
INSERT INTO learning_paths (id, objectives, area) VALUES ($1, $2, $3);

-- name: UpdatePath :exec
UPDATE learning_paths SET objectives = $2, status = $3, area = $4 WHERE id = $1;

-- name: GetPath :one
SELECT e.id, e.title, e.version, p.objectives, p.status, p.area FROM learning_paths p JOIN entities e ON e.id = p.id
WHERE e.id = $1 AND e.user_id = $2 AND e.deleted_at IS NULL;

-- name: ListPaths :many
SELECT e.id, e.title, p.status, p.objectives, p.area,
  (SELECT count(*) FROM topics t JOIN entities te ON te.id = t.id WHERE t.path_id = p.id AND te.deleted_at IS NULL) AS topics,
  coalesce((SELECT sum(s.minutes) FROM study_sessions s JOIN topics t ON t.id = s.topic_id JOIN entities te ON te.id = t.id
            WHERE t.path_id = p.id AND te.deleted_at IS NULL), 0)::bigint AS minutes
FROM learning_paths p JOIN entities e ON e.id = p.id
WHERE e.user_id = sqlc.arg(user_id) AND e.deleted_at IS NULL AND (sqlc.narg(status)::text IS NULL OR p.status = sqlc.narg(status))
  AND (sqlc.narg(area)::text IS NULL OR p.area = sqlc.narg(area))
ORDER BY array_position(ARRAY['active','paused','completed'], p.status), lower(e.title);

-- name: InsertTopic :execrows
INSERT INTO topics (id, path_id, position)
SELECT sqlc.arg(id), e.id, (SELECT coalesce(max(position), 0) + 1 FROM topics WHERE path_id = e.id)
FROM entities e WHERE e.id = sqlc.arg(path_id) AND e.user_id = sqlc.arg(user_id) AND e.kind = 'learning_path' AND e.deleted_at IS NULL;

-- name: SetTopicReview :execrows
UPDATE topics t SET next_review = sqlc.narg(next_review) FROM entities e WHERE e.id = t.id AND t.id = sqlc.arg(id) AND e.user_id = sqlc.arg(user_id);

-- name: GetTopic :one
SELECT e.id, e.title, e.version, t.path_id, t.next_review, pe.title AS path_title, p.area,
  coalesce((SELECT max(l.level) FROM topic_levels l WHERE l.topic_id = t.id), 0)::int AS level
FROM topics t JOIN entities e ON e.id = t.id JOIN entities pe ON pe.id = t.path_id JOIN learning_paths p ON p.id = t.path_id
WHERE e.id = $1 AND e.user_id = $2 AND e.deleted_at IS NULL AND pe.deleted_at IS NULL;

-- name: ListTopics :many
SELECT e.id, e.title, t.next_review,
  coalesce((SELECT max(l.level) FROM topic_levels l WHERE l.topic_id = t.id), 0)::int AS level,
  coalesce((SELECT sum(s.minutes) FROM study_sessions s WHERE s.topic_id = t.id), 0)::bigint AS minutes
FROM topics t JOIN entities e ON e.id = t.id
WHERE t.path_id = $1 AND e.user_id = $2 AND e.deleted_at IS NULL ORDER BY t.position;

-- name: ListTopicsDueForReview :many
SELECT e.id, e.title, t.path_id, t.next_review::date AS next_review, pe.title AS path_title
FROM topics t JOIN entities e ON e.id = t.id JOIN entities pe ON pe.id = t.path_id JOIN learning_paths p ON p.id = t.path_id
WHERE e.user_id = $1 AND e.deleted_at IS NULL AND pe.deleted_at IS NULL AND p.status = 'active' AND t.next_review <= sqlc.arg(today)::date
ORDER BY t.next_review;

-- name: InsertTopicLevel :execrows
INSERT INTO topic_levels (topic_id, level, evidence, evidence_url, reached_day)
SELECT e.id, sqlc.arg(level), sqlc.narg(evidence), sqlc.narg(evidence_url), sqlc.arg(reached_day)
FROM entities e WHERE e.id = sqlc.arg(topic_id) AND e.user_id = sqlc.arg(user_id) AND e.kind = 'topic' AND e.deleted_at IS NULL;

-- name: ListTopicLevels :many
SELECT l.* FROM topic_levels l JOIN entities e ON e.id = l.topic_id WHERE l.topic_id = $1 AND e.user_id = $2 ORDER BY l.reached_day DESC, l.id DESC;

-- name: DeleteTopicLevel :one
DELETE FROM topic_levels l USING entities e WHERE e.id = l.topic_id AND l.id = $1 AND e.user_id = $2 RETURNING l.topic_id;

-- name: InsertStudySession :execrows
INSERT INTO study_sessions (topic_id, day, minutes, activity, notes)
SELECT e.id, sqlc.arg(day), sqlc.arg(minutes), sqlc.arg(activity), sqlc.arg(notes)
FROM entities e WHERE e.id = sqlc.arg(topic_id) AND e.user_id = sqlc.arg(user_id) AND e.kind = 'topic' AND e.deleted_at IS NULL;

-- name: ListStudySessions :many
SELECT s.* FROM study_sessions s JOIN entities e ON e.id = s.topic_id WHERE s.topic_id = $1 AND e.user_id = $2 ORDER BY s.day DESC, s.id DESC;

-- name: DeleteStudySession :one
DELETE FROM study_sessions s USING entities e WHERE e.id = s.topic_id AND s.id = $1 AND e.user_id = $2 RETURNING s.topic_id;

-- name: InsertResource :execrows
INSERT INTO learning_resources (path_id, title, url)
SELECT e.id, sqlc.arg(title), sqlc.narg(url) FROM entities e
WHERE e.id = sqlc.arg(path_id) AND e.user_id = sqlc.arg(user_id) AND e.kind = 'learning_path' AND e.deleted_at IS NULL;

-- name: ListResources :many
SELECT r.* FROM learning_resources r JOIN entities e ON e.id = r.path_id WHERE r.path_id = $1 AND e.user_id = $2 ORDER BY r.done_at NULLS FIRST, r.id;

-- name: ToggleResource :one
UPDATE learning_resources r SET done_at = CASE WHEN r.done_at IS NULL THEN now() END
FROM entities e WHERE e.id = r.path_id AND r.id = $1 AND e.user_id = $2 RETURNING r.path_id;

-- name: DeleteResource :one
DELETE FROM learning_resources r USING entities e WHERE e.id = r.path_id AND r.id = $1 AND e.user_id = $2 RETURNING r.path_id;

-- name: ListAreaTopics :many
SELECT e.id, e.title, t.path_id, t.next_review,
  coalesce((SELECT max(l.level) FROM topic_levels l WHERE l.topic_id = t.id), 0)::int AS level
FROM topics t JOIN entities e ON e.id = t.id JOIN learning_paths p ON p.id = t.path_id JOIN entities pe ON pe.id = p.id
WHERE e.user_id = $1 AND p.area = $2 AND e.deleted_at IS NULL AND pe.deleted_at IS NULL ORDER BY t.path_id, t.position;

-- name: ListAreaEvidence :many
SELECT l.id, l.topic_id, l.level, l.evidence, l.evidence_url, l.reached_day, e.title
FROM topic_levels l JOIN topics t ON t.id = l.topic_id JOIN entities e ON e.id = t.id JOIN learning_paths p ON p.id = t.path_id JOIN entities pe ON pe.id = p.id
WHERE e.user_id = $1 AND p.area = $2 AND l.level >= 3 AND e.deleted_at IS NULL AND pe.deleted_at IS NULL
ORDER BY l.reached_day DESC, l.id DESC LIMIT 12;

-- name: ListAreaStudy :many
SELECT s.id, s.topic_id, s.day, s.minutes, s.activity, s.notes, e.title
FROM study_sessions s JOIN topics t ON t.id = s.topic_id JOIN entities e ON e.id = t.id JOIN learning_paths p ON p.id = t.path_id JOIN entities pe ON pe.id = p.id
WHERE e.user_id = $1 AND p.area = $2 AND e.deleted_at IS NULL AND pe.deleted_at IS NULL
ORDER BY s.day DESC, s.id DESC LIMIT 8;
