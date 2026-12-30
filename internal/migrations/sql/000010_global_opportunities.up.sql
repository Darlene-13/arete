ALTER TABLE entities DROP CONSTRAINT entities_kind_check;
ALTER TABLE entities ADD CONSTRAINT entities_kind_check CHECK (kind IN
  ('journal_entry','note','goal','event','book','learning_path','topic',
   'global_profile','country','pathway','university','programme','funding'));

CREATE TABLE global_records (
  id   uuid PRIMARY KEY,
  kind text NOT NULL,
  data jsonb NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(data) = 'object'),
  FOREIGN KEY (id, kind) REFERENCES entities (id, kind) ON DELETE CASCADE
);

CREATE TABLE global_refs (
  record_id uuid NOT NULL REFERENCES global_records(id) ON DELETE CASCADE,
  field     text NOT NULL,
  target_id uuid NOT NULL REFERENCES global_records(id) ON DELETE CASCADE,
  PRIMARY KEY (record_id, field, target_id),
  CHECK (record_id <> target_id)
);
CREATE INDEX global_refs_target_idx ON global_refs (target_id);
