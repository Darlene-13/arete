DROP TABLE sessions, login_throttle, auth_events;

ALTER TABLE users DROP COLUMN email, DROP COLUMN password_hash;

INSERT INTO users (display_name, timezone)
SELECT '', 'UTC' WHERE NOT EXISTS (SELECT 1 FROM users);
