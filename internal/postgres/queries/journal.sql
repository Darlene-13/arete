-- name: InsertJournalEntry :exec
INSERT INTO journal_entries (id, entry_type, day, body_md, draft) VALUES ($1, $2, $3, $4, $5);

-- name: UpdateJournalEntry :exec
UPDATE journal_entries SET entry_type = $2, day = $3, body_md = $4, draft = $5 WHERE id = $1;

-- name: GetJournalEntry :one
SELECT e.id, e.title, e.version, e.created_at, e.updated_at, j.entry_type, j.day, j.body_md, j.draft
FROM journal_entries j JOIN entities e ON e.id = j.id
WHERE e.id = $1 AND e.user_id = $2 AND e.deleted_at IS NULL;

-- name: ListJournalEntries :many
SELECT e.id, e.title, j.entry_type, j.day, left(j.body_md, 280)::text AS excerpt, e.updated_at, j.draft
FROM journal_entries j JOIN entities e ON e.id = j.id
WHERE e.user_id = sqlc.arg(user_id) AND e.deleted_at IS NULL
  AND (sqlc.narg(entry_type)::text IS NULL OR j.entry_type = sqlc.narg(entry_type))
  AND (j.entry_type <> 'stoic' OR NOT sqlc.arg(hide_stoic)::bool)
  AND NOT (j.draft AND sqlc.arg(hide_drafts)::bool)
  AND (sqlc.narg(from_day)::date IS NULL OR j.day >= sqlc.narg(from_day))
  AND (sqlc.narg(to_day)::date IS NULL OR j.day < sqlc.narg(to_day))
  AND (sqlc.narg(q)::text IS NULL OR e.search @@ (websearch_to_tsquery('english', sqlc.narg(q)) || websearch_to_tsquery('simple', sqlc.narg(q))))
  AND (sqlc.narg(tag)::text IS NULL OR EXISTS (SELECT 1 FROM entity_tags et JOIN tags t ON t.id = et.tag_id
       WHERE et.entity_id = e.id AND lower(t.name) = lower(sqlc.narg(tag))))
ORDER BY j.day DESC, e.created_at DESC
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: JournalMonths :many
SELECT date_trunc('month', j.day)::date AS month, count(*) AS entries
FROM journal_entries j JOIN entities e ON e.id = j.id
WHERE e.user_id = $1 AND e.deleted_at IS NULL AND j.entry_type <> 'stoic' GROUP BY 1 ORDER BY 1 DESC;

-- name: ListJournalDrafts :many
SELECT e.id, e.title, j.entry_type, j.day, left(j.body_md, 280)::text AS excerpt, e.updated_at, j.draft
FROM journal_entries j JOIN entities e ON e.id = j.id
WHERE e.user_id = $1 AND e.deleted_at IS NULL AND j.draft ORDER BY e.updated_at DESC LIMIT 50;

-- name: ListStoicEntries :many
SELECT e.id, e.title, j.day, j.draft, left(j.body_md, 280)::text AS excerpt
FROM journal_entries j JOIN entities e ON e.id = j.id
WHERE e.user_id = $1 AND e.deleted_at IS NULL AND j.entry_type = 'stoic' ORDER BY j.day DESC, e.created_at;

-- name: LatestRevisionTime :one
SELECT coalesce(max(created_at), '-infinity'::timestamptz)::timestamptz < now() - interval '10 minutes' AS due
FROM journal_revisions WHERE entry_id = $1;

-- name: InsertRevision :exec
INSERT INTO journal_revisions (entry_id, version, title, body_md, reason) VALUES ($1, $2, $3, $4, $5);

-- name: ListRevisions :many
SELECT r.id, r.version, r.title, r.reason, r.created_at, length(r.body_md)::int AS size
FROM journal_revisions r JOIN entities e ON e.id = r.entry_id
WHERE r.entry_id = $1 AND e.user_id = $2 AND e.deleted_at IS NULL ORDER BY r.created_at DESC LIMIT 100;

-- name: GetRevision :one
SELECT r.* FROM journal_revisions r JOIN entities e ON e.id = r.entry_id
WHERE r.id = $1 AND r.entry_id = $2 AND e.user_id = $3 AND e.deleted_at IS NULL;

-- name: InsertNote :exec
INSERT INTO notes (id, note_type, body_md, source_url, locator) VALUES ($1, $2, $3, $4, $5);

-- name: UpdateNote :exec
UPDATE notes SET note_type = $2, body_md = $3, source_url = $4, locator = $5 WHERE id = $1;

-- name: GetNote :one
SELECT e.id, e.title, e.version, e.created_at, e.updated_at, n.note_type, n.body_md, n.source_url, n.locator
FROM notes n JOIN entities e ON e.id = n.id
WHERE e.id = $1 AND e.user_id = $2 AND e.deleted_at IS NULL;

-- name: ListNotes :many
SELECT e.id, e.title, n.note_type, left(n.body_md, 280)::text AS excerpt, e.updated_at
FROM notes n JOIN entities e ON e.id = n.id
WHERE e.user_id = sqlc.arg(user_id) AND e.deleted_at IS NULL
  AND (sqlc.narg(note_type)::text IS NULL OR n.note_type = sqlc.narg(note_type))
ORDER BY e.created_at DESC LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: ListNotesLinkedTo :many
SELECT e.id, e.title, n.note_type, n.body_md, n.locator, e.created_at
FROM links l JOIN entities e ON e.id = CASE WHEN l.from_id = sqlc.arg(id) THEN l.to_id ELSE l.from_id END
JOIN notes n ON n.id = e.id
WHERE (l.from_id = sqlc.arg(id) OR l.to_id = sqlc.arg(id)) AND e.user_id = sqlc.arg(user_id) AND e.deleted_at IS NULL
ORDER BY e.created_at;
