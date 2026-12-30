CREATE TABLE task_categories (
  id         uuid PRIMARY KEY DEFAULT uuidv7(),
  user_id    uuid NOT NULL REFERENCES users(id),
  name       text NOT NULL CHECK (name <> ''),
  colour     smallint NOT NULL DEFAULT 0 CHECK (colour BETWEEN 0 AND 5),
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX task_categories_name_key ON task_categories (user_id, lower(name));

INSERT INTO task_categories (user_id, name, colour)
SELECT u.id, c.name, c.colour FROM users u
CROSS JOIN (VALUES ('Work', 0), ('Personal', 1), ('Study', 2), ('Health', 3), ('Errands', 4)) AS c (name, colour);

ALTER TABLE tasks
  ADD COLUMN notes       text NOT NULL DEFAULT '',
  ADD COLUMN at_minute   smallint CHECK (at_minute BETWEEN 0 AND 1439),
  ADD COLUMN category_id uuid REFERENCES task_categories(id) ON DELETE SET NULL,
  ADD COLUMN starred     boolean NOT NULL DEFAULT false,
  ADD COLUMN repeats     text NOT NULL DEFAULT '' CHECK (repeats IN ('', 'daily', 'weekdays', 'weekly', 'monthly')),
  ADD COLUMN month_day   smallint CHECK (month_day BETWEEN 1 AND 31),
  ADD COLUMN follows_id  uuid REFERENCES tasks(id) ON DELETE SET NULL,
  ADD CONSTRAINT tasks_time_needs_day CHECK (at_minute IS NULL OR due_day IS NOT NULL),
  ADD CONSTRAINT tasks_repeat_needs_day CHECK (repeats = '' OR due_day IS NOT NULL);
CREATE INDEX tasks_follows_idx ON tasks (follows_id) WHERE follows_id IS NOT NULL;
CREATE INDEX tasks_category_idx ON tasks (category_id) WHERE category_id IS NOT NULL;
