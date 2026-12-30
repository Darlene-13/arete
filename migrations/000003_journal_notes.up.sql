CREATE TABLE journal_entries (
  id         uuid PRIMARY KEY,
  kind       text NOT NULL DEFAULT 'journal_entry' CHECK (kind = 'journal_entry'),
  entry_type text NOT NULL DEFAULT 'free' CHECK (entry_type IN
             ('free','daily','gratitude','reflection','lesson','experience','observation')),
  day        date NOT NULL,
  body_md    text NOT NULL DEFAULT '',
  FOREIGN KEY (id, kind) REFERENCES entities (id, kind) ON DELETE CASCADE
);
CREATE INDEX journal_day_idx ON journal_entries (day DESC);

CREATE TABLE journal_revisions (
  id         uuid PRIMARY KEY DEFAULT uuidv7(),
  entry_id   uuid NOT NULL REFERENCES journal_entries(id) ON DELETE CASCADE,
  version    integer NOT NULL,
  title      text NOT NULL,
  body_md    text NOT NULL,
  reason     text NOT NULL CHECK (reason IN ('checkpoint','conflict','restore')),
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX journal_revisions_entry_idx ON journal_revisions (entry_id, created_at DESC);

CREATE TABLE notes (
  id         uuid PRIMARY KEY,
  kind       text NOT NULL DEFAULT 'note' CHECK (kind = 'note'),
  note_type  text NOT NULL CHECK (note_type IN
             ('capture','idea','question','observation','principle','quote','argument',
              'essay_idea','research_question','passage','lesson')),
  body_md    text NOT NULL DEFAULT '',
  source_url text,
  locator    text,
  FOREIGN KEY (id, kind) REFERENCES entities (id, kind) ON DELETE CASCADE
);
