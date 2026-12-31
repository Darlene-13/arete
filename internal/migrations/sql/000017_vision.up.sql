CREATE TABLE vision_boards (
  user_id uuid PRIMARY KEY REFERENCES users(id),
  ready   boolean NOT NULL DEFAULT false,
  italic  boolean NOT NULL DEFAULT false
);
CREATE TABLE vision_pictures (
  id         uuid PRIMARY KEY DEFAULT uuidv7(),
  user_id    uuid NOT NULL REFERENCES users(id),
  caption    text NOT NULL DEFAULT '' CHECK (char_length(caption) <= 160),
  note       text NOT NULL DEFAULT '' CHECK (char_length(note) <= 2000),
  pin        text NOT NULL DEFAULT '' CHECK (pin ~ '^[0-9]*$'),
  width      integer NOT NULL CHECK (width > 0),
  height     integer NOT NULL CHECK (height > 0),
  image      bytea NOT NULL CHECK (octet_length(image) <= 3145728),
  position   integer NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX vision_pictures_user_idx ON vision_pictures (user_id, position);
CREATE TABLE vision_followups (
  picture_id uuid NOT NULL REFERENCES vision_pictures(id) ON DELETE CASCADE,
  month      date NOT NULL CHECK (extract(day FROM month) = 1),
  status     text NOT NULL CHECK (status IN ('closer', 'not_started', 'stuck', 'happened')),
  did        text NOT NULL DEFAULT '' CHECK (char_length(did) <= 2000),
  next       text NOT NULL DEFAULT '' CHECK (char_length(next) <= 2000),
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (picture_id, month)
);
