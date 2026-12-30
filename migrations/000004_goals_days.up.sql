CREATE TABLE goals (
  id          uuid PRIMARY KEY,
  kind        text NOT NULL DEFAULT 'goal' CHECK (kind = 'goal'),
  description text NOT NULL DEFAULT '',
  status      text NOT NULL DEFAULT 'active' CHECK (status IN ('active','paused','achieved','released')),
  target_day  date,
  closed_at   timestamptz,
  CHECK ((status IN ('achieved','released')) = (closed_at IS NOT NULL)),
  FOREIGN KEY (id, kind) REFERENCES entities (id, kind) ON DELETE CASCADE
);
CREATE TABLE milestones (
  id         uuid PRIMARY KEY DEFAULT uuidv7(),
  goal_id    uuid NOT NULL REFERENCES goals(id) ON DELETE CASCADE,
  title      text NOT NULL,
  position   integer NOT NULL,
  due_day    date,
  reached_at timestamptz
);
CREATE INDEX milestones_goal_idx ON milestones (goal_id, position);
CREATE TABLE tasks (
  id           uuid PRIMARY KEY DEFAULT uuidv7(),
  user_id      uuid NOT NULL REFERENCES users(id),
  goal_id      uuid REFERENCES goals(id) ON DELETE SET NULL,
  title        text NOT NULL,
  due_day      date,
  priority_day date,
  completed_at timestamptz,
  created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX tasks_open_idx ON tasks (user_id, due_day) WHERE completed_at IS NULL;
CREATE INDEX tasks_done_idx ON tasks (user_id, completed_at) WHERE completed_at IS NOT NULL;
CREATE TABLE habits (
  id          uuid PRIMARY KEY DEFAULT uuidv7(),
  user_id     uuid NOT NULL REFERENCES users(id),
  goal_id     uuid REFERENCES goals(id) ON DELETE SET NULL,
  name        text NOT NULL,
  started_day date NOT NULL,
  archived_at timestamptz
);
CREATE TABLE habit_entries (
  habit_id uuid NOT NULL REFERENCES habits(id) ON DELETE CASCADE,
  day      date NOT NULL,
  note     text,
  PRIMARY KEY (habit_id, day)
);
CREATE TABLE events (
  id        uuid PRIMARY KEY,
  kind      text NOT NULL DEFAULT 'event' CHECK (kind = 'event'),
  day       date NOT NULL,
  starts_at timestamptz,
  ends_at   timestamptz,
  details   text NOT NULL DEFAULT '',
  CHECK (ends_at IS NULL OR ends_at >= starts_at),
  FOREIGN KEY (id, kind) REFERENCES entities (id, kind) ON DELETE CASCADE
);
CREATE TABLE day_ratings (
  user_id   uuid NOT NULL REFERENCES users(id),
  day       date NOT NULL,
  dimension text NOT NULL CHECK (dimension IN
            ('productivity','learning','discipline','wellbeing','relationships','satisfaction')),
  score     smallint NOT NULL CHECK (score BETWEEN 1 AND 5),
  PRIMARY KEY (user_id, day, dimension)
);
CREATE INDEX events_day_idx ON events (day);
CREATE INDEX habit_entries_day_idx ON habit_entries (day);
