CREATE TABLE users (
  id            uuid PRIMARY KEY DEFAULT uuidv7(),
  email         text NOT NULL,
  password_hash text NOT NULL,
  display_name  text NOT NULL,
  timezone      text NOT NULL,
  day_starts_at smallint NOT NULL DEFAULT 0 CHECK (day_starts_at BETWEEN 0 AND 6),
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX users_email_key ON users (lower(email));
CREATE UNIQUE INDEX users_single_owner ON users ((true));

CREATE TABLE sessions (
  token_hash    bytea PRIMARY KEY CHECK (octet_length(token_hash) = 32),
  user_id       uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  created_at    timestamptz NOT NULL DEFAULT now(),
  last_seen_at  timestamptz NOT NULL DEFAULT now(),
  expires_at    timestamptz NOT NULL,
  user_agent    text
);
CREATE INDEX sessions_user_idx ON sessions (user_id);

CREATE TABLE login_throttle (
  key           text PRIMARY KEY,
  window_start  timestamptz NOT NULL,
  failures      integer NOT NULL DEFAULT 0,
  blocked_until timestamptz
);

CREATE TABLE auth_events (
  id          uuid PRIMARY KEY DEFAULT uuidv7(),
  user_id     uuid REFERENCES users(id) ON DELETE SET NULL,
  event       text NOT NULL,
  occurred_at timestamptz NOT NULL DEFAULT now()
);
