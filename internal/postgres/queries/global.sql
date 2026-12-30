-- name: ListGlobalRecords :many
SELECT e.id, e.kind, e.title, e.version, e.updated_at, r.data
FROM global_records r JOIN entities e ON e.id = r.id
WHERE e.user_id = $1 AND e.deleted_at IS NULL ORDER BY lower(e.title), e.id;

-- name: ListGlobalRefs :many
SELECT f.record_id, f.field, f.target_id FROM global_refs f JOIN entities e ON e.id = f.record_id
WHERE e.user_id = $1 AND e.deleted_at IS NULL;

-- name: InsertGlobalRecord :exec
INSERT INTO global_records (id, kind, data) VALUES ($1, $2, $3);

-- name: UpdateGlobalRecord :exec
UPDATE global_records SET data = $2 WHERE id = $1;

-- name: ClearGlobalRefs :exec
DELETE FROM global_refs WHERE record_id = $1;

-- name: AddGlobalRef :execrows
INSERT INTO global_refs (record_id, field, target_id)
SELECT sqlc.arg(record_id), sqlc.arg(field), e.id FROM entities e
WHERE e.id = sqlc.arg(target_id) AND e.user_id = sqlc.arg(user_id) AND e.kind = sqlc.arg(kind) AND e.deleted_at IS NULL;
