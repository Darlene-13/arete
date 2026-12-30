ALTER TABLE learning_paths ADD COLUMN area text NOT NULL DEFAULT ''
  CHECK (area IN ('', 'backend', 'infrastructure', 'agentic'));
