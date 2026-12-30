CREATE TABLE entities (
  id         uuid PRIMARY KEY DEFAULT uuidv7(),
  user_id    uuid NOT NULL REFERENCES users(id),
  kind       text NOT NULL CHECK (kind IN
             ('journal_entry','note','goal','event','book','learning_path','topic')),
  title      text NOT NULL DEFAULT '',
  search     tsvector NOT NULL DEFAULT ''::tsvector,
  version    integer NOT NULL DEFAULT 1,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz,
  UNIQUE (id, kind)
);
CREATE INDEX entities_live_idx   ON entities (user_id, kind, updated_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX entities_search_idx ON entities USING gin (search) WHERE deleted_at IS NULL;

CREATE TABLE links (
  from_id    uuid NOT NULL REFERENCES entities(id) ON DELETE CASCADE,
  to_id      uuid NOT NULL REFERENCES entities(id) ON DELETE CASCADE,
  relation   text NOT NULL DEFAULT 'related',
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (from_id, to_id, relation),
  CHECK (from_id <> to_id)
);
CREATE INDEX links_to_idx ON links (to_id);

CREATE TABLE tags (
  id      uuid PRIMARY KEY DEFAULT uuidv7(),
  user_id uuid NOT NULL REFERENCES users(id),
  name    text NOT NULL
);
CREATE UNIQUE INDEX tags_name_key ON tags (user_id, lower(name));
CREATE TABLE entity_tags (
  entity_id uuid NOT NULL REFERENCES entities(id) ON DELETE CASCADE,
  tag_id    uuid NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
  PRIMARY KEY (entity_id, tag_id)
);
CREATE INDEX entity_tags_tag_idx ON entity_tags (tag_id);
