ALTER TABLE books
  ADD COLUMN why  text NOT NULL DEFAULT '' CHECK (char_length(why) <= 2000),
  ADD COLUMN aims text NOT NULL DEFAULT '' CHECK (char_length(aims) <= 2000);
