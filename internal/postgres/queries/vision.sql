-- name: LockVision :exec
SELECT 1 FROM users WHERE id = $1 FOR UPDATE;

-- name: CountVisionPictures :one
SELECT count(*) FROM vision_pictures WHERE user_id = $1;

-- name: InsertVisionPicture :exec
INSERT INTO vision_pictures (user_id, caption, pin, width, height, image, position)
SELECT sqlc.arg(user_id)::uuid, sqlc.arg(caption), sqlc.arg(pin), sqlc.arg(width), sqlc.arg(height), sqlc.arg(image),
  (SELECT coalesce(max(position), 0) + 1 FROM vision_pictures WHERE user_id = sqlc.arg(user_id)::uuid);

-- name: ListVisionPictures :many
SELECT p.id, p.caption, p.note, p.pin, p.width, p.height, p.created_at,
  coalesce((SELECT f.status FROM vision_followups f WHERE f.picture_id = p.id ORDER BY f.month DESC LIMIT 1), '')::text AS status
FROM vision_pictures p WHERE p.user_id = $1 ORDER BY p.position, p.id;

-- name: GetVisionImage :one
SELECT image FROM vision_pictures WHERE id = $1 AND user_id = $2;

-- name: WriteVisionPicture :execrows
UPDATE vision_pictures SET caption = $3, note = $4 WHERE id = $1 AND user_id = $2;

-- name: OrderVisionPictures :exec
UPDATE vision_pictures SET position = array_position(sqlc.arg(ids)::uuid[], id) WHERE user_id = sqlc.arg(user_id) AND id = ANY(sqlc.arg(ids)::uuid[]);

-- name: DeleteVisionPicture :execrows
DELETE FROM vision_pictures WHERE id = $1 AND user_id = $2;

-- name: GetVisionBoard :one
SELECT * FROM vision_boards WHERE user_id = $1;

-- name: SetVisionItalic :exec
INSERT INTO vision_boards (user_id, italic) VALUES ($1, $2) ON CONFLICT (user_id) DO UPDATE SET italic = excluded.italic;

-- name: SetVisionReady :exec
INSERT INTO vision_boards (user_id, ready) VALUES ($1, $2) ON CONFLICT (user_id) DO UPDATE SET ready = excluded.ready;

-- name: ListVisionFollowUps :many
SELECT f.* FROM vision_followups f JOIN vision_pictures p ON p.id = f.picture_id
WHERE p.user_id = $1 AND f.month <= sqlc.arg(month) ORDER BY f.month DESC;

-- name: SaveVisionFollowUp :exec
INSERT INTO vision_followups (picture_id, month, status, did, next) VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (picture_id, month) DO UPDATE SET status = excluded.status, did = excluded.did, next = excluded.next, updated_at = now();

-- name: DeleteVisionFollowUp :exec
DELETE FROM vision_followups WHERE picture_id = $1 AND month = $2;

-- name: VisionFollowUpDue :one
SELECT EXISTS (SELECT 1 FROM vision_pictures p WHERE p.user_id = $1)
  AND NOT EXISTS (SELECT 1 FROM vision_followups f JOIN vision_pictures p ON p.id = f.picture_id WHERE p.user_id = $1 AND f.month = sqlc.arg(month));
