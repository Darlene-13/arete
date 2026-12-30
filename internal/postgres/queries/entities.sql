-- name: InsertEntity :exec
INSERT INTO entities (id, user_id, kind, title, search)
VALUES (sqlc.arg(id), sqlc.arg(user_id), sqlc.arg(kind), sqlc.arg(title),
  setweight(to_tsvector('english', sqlc.arg(title)::text), 'A') ||
  setweight(to_tsvector('simple',  sqlc.arg(title)::text), 'A') ||
  setweight(to_tsvector('english', sqlc.arg(body)::text), 'B'));

-- name: UpdateEntity :one
UPDATE entities SET title = sqlc.arg(title), version = version + 1, updated_at = now(),
  search = setweight(to_tsvector('english', sqlc.arg(title)::text), 'A') ||
           setweight(to_tsvector('simple',  sqlc.arg(title)::text), 'A') ||
           setweight(to_tsvector('english', sqlc.arg(body)::text), 'B')
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id) AND kind = sqlc.arg(kind)
  AND version = sqlc.arg(version) AND deleted_at IS NULL
RETURNING version;

-- name: GetEntity :one
SELECT id, user_id, kind, title, version, created_at, updated_at, deleted_at
FROM entities WHERE id = $1 AND user_id = $2;

-- name: TrashEntity :execrows
UPDATE entities SET deleted_at = now(), version = version + 1
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL;

-- name: RestoreEntity :execrows
UPDATE entities SET deleted_at = NULL, version = version + 1, updated_at = now()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NOT NULL;

-- name: DestroyEntity :execrows
DELETE FROM entities WHERE id = $1 AND user_id = $2 AND deleted_at IS NOT NULL;

-- name: DestroyTopicsOfPath :exec
DELETE FROM entities USING topics, entities AS path
WHERE entities.id = topics.id AND path.id = topics.path_id
  AND topics.path_id = $1 AND path.user_id = $2 AND path.deleted_at IS NOT NULL;

-- name: ListTrash :many
SELECT e.id, e.kind, e.title, e.deleted_at FROM entities e
WHERE e.user_id = $1 AND e.deleted_at IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM topics t JOIN entities p ON p.id = t.path_id WHERE t.id = e.id AND p.deleted_at IS NOT NULL)
ORDER BY e.deleted_at DESC LIMIT 200;

-- name: SearchEntities :many
SELECT e.id, e.kind, e.title, e.updated_at,
  ts_rank(e.search, websearch_to_tsquery('english', sqlc.arg(q)::text) || websearch_to_tsquery('simple', sqlc.arg(q)::text))::float4 AS rank
FROM entities e
WHERE e.user_id = sqlc.arg(user_id) AND e.deleted_at IS NULL
  AND e.search @@ (websearch_to_tsquery('english', sqlc.arg(q)::text) || websearch_to_tsquery('simple', sqlc.arg(q)::text))
ORDER BY rank DESC, e.updated_at DESC LIMIT 60;

-- name: ListEntitiesByTag :many
SELECT e.id, e.kind, e.title, e.updated_at
FROM entities e JOIN entity_tags et ON et.entity_id = e.id JOIN tags t ON t.id = et.tag_id
WHERE e.user_id = sqlc.arg(user_id) AND e.deleted_at IS NULL AND lower(t.name) = lower(sqlc.arg(tag)::text)
ORDER BY e.updated_at DESC LIMIT 200;

-- name: LinkCandidates :many
SELECT e.id, e.kind, e.title FROM entities e
WHERE e.user_id = sqlc.arg(user_id) AND e.deleted_at IS NULL AND e.id <> sqlc.arg(id) AND e.title <> ''
  AND strpos(lower(e.title), lower(sqlc.arg(q)::text)) > 0
  AND NOT EXISTS (SELECT 1 FROM links l WHERE (l.from_id = sqlc.arg(id) AND l.to_id = e.id) OR (l.to_id = sqlc.arg(id) AND l.from_id = e.id))
ORDER BY e.updated_at DESC LIMIT 8;

-- name: ListLinked :many
SELECT e.id, e.kind, e.title FROM links l
JOIN entities e ON e.id = CASE WHEN l.from_id = sqlc.arg(id) THEN l.to_id ELSE l.from_id END
WHERE (l.from_id = sqlc.arg(id) OR l.to_id = sqlc.arg(id))
  AND e.user_id = sqlc.arg(user_id) AND e.deleted_at IS NULL
ORDER BY e.kind, e.title;

-- name: InsertLink :execrows
INSERT INTO links (from_id, to_id)
SELECT a.id, b.id FROM entities a, entities b
WHERE a.id = sqlc.arg(from_id) AND b.id = sqlc.arg(to_id)
  AND a.user_id = sqlc.arg(user_id) AND b.user_id = sqlc.arg(user_id)
  AND a.deleted_at IS NULL AND b.deleted_at IS NULL AND a.id <> b.id
  AND NOT EXISTS (SELECT 1 FROM links l WHERE l.from_id = b.id AND l.to_id = a.id)
ON CONFLICT DO NOTHING;

-- name: DeleteLink :exec
DELETE FROM links l USING entities e
WHERE e.id = sqlc.arg(a) AND e.user_id = sqlc.arg(user_id)
  AND ((l.from_id = sqlc.arg(a) AND l.to_id = sqlc.arg(b)) OR (l.from_id = sqlc.arg(b) AND l.to_id = sqlc.arg(a)));

-- name: UpsertTag :one
INSERT INTO tags (user_id, name) VALUES ($1, $2)
ON CONFLICT (user_id, lower(name)) DO UPDATE SET name = tags.name RETURNING id;

-- name: ClearEntityTags :exec
DELETE FROM entity_tags WHERE entity_id = $1;

-- name: AddEntityTag :exec
INSERT INTO entity_tags (entity_id, tag_id) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: ListEntityTags :many
SELECT t.name FROM entity_tags et JOIN tags t ON t.id = et.tag_id WHERE et.entity_id = $1 ORDER BY lower(t.name);

-- name: ListTagsInUse :many
SELECT t.name, count(*) AS uses FROM tags t
JOIN entity_tags et ON et.tag_id = t.id JOIN entities e ON e.id = et.entity_id
WHERE t.user_id = $1 AND e.deleted_at IS NULL GROUP BY t.id ORDER BY uses DESC, lower(t.name) LIMIT 40;

-- name: TrashTopicsOfPath :exec
UPDATE entities SET deleted_at = now(), version = version + 1
WHERE user_id = $2 AND deleted_at IS NULL AND id IN (SELECT id FROM topics WHERE path_id = $1);

-- name: RestoreTopicsOfPath :exec
UPDATE entities SET deleted_at = NULL, version = version + 1
WHERE entities.user_id = $2 AND id IN (SELECT id FROM topics WHERE path_id = $1)
  AND deleted_at = (SELECT p.deleted_at FROM entities p WHERE p.id = $1);
