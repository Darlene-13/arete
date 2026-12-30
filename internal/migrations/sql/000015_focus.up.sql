CREATE TABLE focus_sessions (
  id         uuid PRIMARY KEY,
  user_id    uuid NOT NULL REFERENCES users(id),
  task_id    uuid REFERENCES tasks(id) ON DELETE SET NULL,
  label      text NOT NULL DEFAULT '',
  day        date NOT NULL,
  started_at timestamptz NOT NULL,
  seconds    int NOT NULL CHECK (seconds BETWEEN 60 AND 14400)
);
CREATE INDEX focus_sessions_day_idx ON focus_sessions (user_id, day);
CREATE INDEX focus_sessions_task_idx ON focus_sessions (task_id) WHERE task_id IS NOT NULL;
