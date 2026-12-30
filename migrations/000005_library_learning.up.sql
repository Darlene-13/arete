CREATE TABLE books (
  id            uuid PRIMARY KEY,
  kind          text NOT NULL DEFAULT 'book' CHECK (kind = 'book'),
  author        text NOT NULL DEFAULT '',
  category      text NOT NULL,
  status        text NOT NULL DEFAULT 'want_to_read' CHECK (status IN
                ('want_to_read','reading','completed','paused','abandoned')),
  page_count    integer CHECK (page_count > 0),
  started_day   date,
  completed_day date,
  rating        smallint CHECK (rating BETWEEN 1 AND 5),
  FOREIGN KEY (id, kind) REFERENCES entities (id, kind) ON DELETE CASCADE
);
CREATE TABLE reading_sessions (
  id       uuid PRIMARY KEY DEFAULT uuidv7(),
  book_id  uuid NOT NULL REFERENCES books(id) ON DELETE CASCADE,
  day      date NOT NULL,
  end_page integer CHECK (end_page >= 0),
  minutes  integer CHECK (minutes > 0)
);
CREATE INDEX reading_sessions_book_idx ON reading_sessions (book_id, day);
CREATE TABLE learning_paths (
  id         uuid PRIMARY KEY,
  kind       text NOT NULL DEFAULT 'learning_path' CHECK (kind = 'learning_path'),
  objectives text NOT NULL DEFAULT '',
  status     text NOT NULL DEFAULT 'active' CHECK (status IN ('active','paused','completed')),
  FOREIGN KEY (id, kind) REFERENCES entities (id, kind) ON DELETE CASCADE
);
CREATE TABLE topics (
  id          uuid PRIMARY KEY,
  kind        text NOT NULL DEFAULT 'topic' CHECK (kind = 'topic'),
  path_id     uuid NOT NULL REFERENCES learning_paths(id) ON DELETE CASCADE,
  position    integer NOT NULL,
  next_review date,
  FOREIGN KEY (id, kind) REFERENCES entities (id, kind) ON DELETE CASCADE
);
CREATE TABLE topic_levels (
  id           uuid PRIMARY KEY DEFAULT uuidv7(),
  topic_id     uuid NOT NULL REFERENCES topics(id) ON DELETE CASCADE,
  level        smallint NOT NULL CHECK (level BETWEEN 1 AND 5),
  evidence     text,
  evidence_url text,
  reached_day  date NOT NULL,
  CHECK (level < 3 OR evidence IS NOT NULL OR evidence_url IS NOT NULL)
);
CREATE TABLE study_sessions (
  id       uuid PRIMARY KEY DEFAULT uuidv7(),
  topic_id uuid NOT NULL REFERENCES topics(id) ON DELETE CASCADE,
  day      date NOT NULL,
  minutes  integer NOT NULL CHECK (minutes > 0),
  activity text NOT NULL CHECK (activity IN ('read','watch','explain','practise','build','review')),
  notes    text NOT NULL DEFAULT ''
);
CREATE INDEX study_sessions_topic_idx ON study_sessions (topic_id, day);

CREATE TABLE learning_resources (
  id       uuid PRIMARY KEY DEFAULT uuidv7(),
  path_id  uuid NOT NULL REFERENCES learning_paths(id) ON DELETE CASCADE,
  title    text NOT NULL,
  url      text,
  done_at  timestamptz
);
CREATE INDEX learning_resources_path_idx ON learning_resources (path_id);
CREATE INDEX topics_path_idx ON topics (path_id, position);
CREATE INDEX topic_levels_topic_idx ON topic_levels (topic_id, level DESC);
