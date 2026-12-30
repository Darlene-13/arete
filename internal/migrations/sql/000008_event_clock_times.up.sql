ALTER TABLE events RENAME COLUMN starts_at TO old_starts_at;
ALTER TABLE events RENAME COLUMN ends_at TO old_ends_at;
ALTER TABLE events ADD COLUMN starts_at timestamp, ADD COLUMN ends_at timestamp;

UPDATE events v
SET starts_at = v.old_starts_at AT TIME ZONE u.timezone, ends_at = v.old_ends_at AT TIME ZONE u.timezone
FROM entities e JOIN users u ON u.id = e.user_id
WHERE e.id = v.id;

ALTER TABLE events DROP COLUMN old_starts_at, DROP COLUMN old_ends_at;
ALTER TABLE events ADD CHECK (ends_at IS NULL OR (starts_at IS NOT NULL AND ends_at >= starts_at));
