CREATE TABLE work_items (
  id         uuid PRIMARY KEY DEFAULT uuidv7(),
  user_id    uuid NOT NULL REFERENCES users(id),
  day        date NOT NULL,
  what       text NOT NULL CHECK (what <> ''),
  why        text NOT NULL DEFAULT '',
  project    text NOT NULL DEFAULT '',
  pending    text NOT NULL DEFAULT '',
  done_day   date,
  created_at timestamptz NOT NULL DEFAULT now(),
  CHECK (done_day >= day)
);
CREATE INDEX work_items_day_idx ON work_items (user_id, day);
CREATE INDEX work_items_done_idx ON work_items (user_id, done_day);
