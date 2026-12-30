CREATE TABLE exercises (
  id          uuid PRIMARY KEY DEFAULT uuidv7(),
  user_id     uuid NOT NULL REFERENCES users(id),
  name        text NOT NULL CHECK (name <> ''),
  measure     text NOT NULL CHECK (measure IN ('weight_reps', 'reps', 'time', 'distance_time')),
  muscle      text NOT NULL CHECK (muscle IN ('chest', 'back', 'shoulders', 'biceps', 'triceps', 'quads', 'hamstrings', 'glutes', 'calves', 'core', 'cardio', 'full_body')),
  equipment   text NOT NULL DEFAULT '' CHECK (equipment IN ('', 'barbell', 'dumbbell', 'machine', 'cable', 'bodyweight', 'kettlebell', 'band')),
  notes       text NOT NULL DEFAULT '',
  archived_at timestamptz,
  created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX exercises_name_key ON exercises (user_id, lower(name));

CREATE TABLE routines (
  id         uuid PRIMARY KEY DEFAULT uuidv7(),
  user_id    uuid NOT NULL REFERENCES users(id),
  name       text NOT NULL CHECK (name <> ''),
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE routine_exercises (
  id          uuid PRIMARY KEY DEFAULT uuidv7(),
  routine_id  uuid NOT NULL REFERENCES routines(id) ON DELETE CASCADE,
  exercise_id uuid NOT NULL REFERENCES exercises(id) ON DELETE CASCADE,
  position    int NOT NULL,
  sets        smallint NOT NULL DEFAULT 3 CHECK (sets BETWEEN 1 AND 20),
  target      text NOT NULL DEFAULT ''
);
CREATE INDEX routine_exercises_routine_idx ON routine_exercises (routine_id, position);
CREATE INDEX routine_exercises_exercise_idx ON routine_exercises (exercise_id);

CREATE TABLE workouts (
  id          uuid PRIMARY KEY DEFAULT uuidv7(),
  user_id     uuid NOT NULL REFERENCES users(id),
  name        text NOT NULL CHECK (name <> ''),
  day         date NOT NULL,
  notes       text NOT NULL DEFAULT '',
  minutes     smallint CHECK (minutes BETWEEN 1 AND 1440),
  started_at  timestamptz NOT NULL DEFAULT now(),
  finished_at timestamptz
);
CREATE UNIQUE INDEX workouts_one_open_key ON workouts (user_id) WHERE finished_at IS NULL;
CREATE INDEX workouts_day_idx ON workouts (user_id, day);
CREATE TABLE workout_exercises (
  id          uuid PRIMARY KEY DEFAULT uuidv7(),
  workout_id  uuid NOT NULL REFERENCES workouts(id) ON DELETE CASCADE,
  exercise_id uuid NOT NULL REFERENCES exercises(id),
  position    int NOT NULL,
  sets        smallint NOT NULL DEFAULT 0,
  target      text NOT NULL DEFAULT ''
);
CREATE INDEX workout_exercises_workout_idx ON workout_exercises (workout_id, position);
CREATE INDEX workout_exercises_exercise_idx ON workout_exercises (exercise_id);
CREATE TABLE workout_sets (
  id                  uuid PRIMARY KEY DEFAULT uuidv7(),
  workout_exercise_id uuid NOT NULL REFERENCES workout_exercises(id) ON DELETE CASCADE,
  kind                text NOT NULL DEFAULT 'normal' CHECK (kind IN ('normal', 'warmup', 'drop', 'failure')),
  grams               int CHECK (grams BETWEEN 0 AND 1000000),
  reps                int CHECK (reps BETWEEN 1 AND 1000),
  seconds             int CHECK (seconds BETWEEN 1 AND 86400),
  metres              int CHECK (metres BETWEEN 1 AND 1000000),
  created_at          timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX workout_sets_exercise_idx ON workout_sets (workout_exercise_id);

CREATE TABLE body_weights (
  user_id uuid NOT NULL REFERENCES users(id),
  day     date NOT NULL,
  grams   int NOT NULL CHECK (grams BETWEEN 20000 AND 400000),
  PRIMARY KEY (user_id, day)
);

INSERT INTO exercises (user_id, name, measure, muscle, equipment)
SELECT u.id, x.* FROM users u CROSS JOIN (VALUES
  ('Bench press', 'weight_reps', 'chest', 'barbell'), ('Incline dumbbell press', 'weight_reps', 'chest', 'dumbbell'), ('Chest fly', 'weight_reps', 'chest', 'cable'), ('Press-up', 'reps', 'chest', 'bodyweight'),
  ('Lat pulldown', 'weight_reps', 'back', 'cable'), ('Seated row', 'weight_reps', 'back', 'cable'), ('Bent-over row', 'weight_reps', 'back', 'barbell'), ('Pull-up', 'reps', 'back', 'bodyweight'),
  ('Overhead press', 'weight_reps', 'shoulders', 'barbell'), ('Dumbbell shoulder press', 'weight_reps', 'shoulders', 'dumbbell'), ('Lateral raise', 'weight_reps', 'shoulders', 'dumbbell'), ('Face pull', 'weight_reps', 'shoulders', 'cable'),
  ('Biceps curl', 'weight_reps', 'biceps', 'dumbbell'), ('Hammer curl', 'weight_reps', 'biceps', 'dumbbell'), ('Triceps pushdown', 'weight_reps', 'triceps', 'cable'), ('Dips', 'reps', 'triceps', 'bodyweight'),
  ('Back squat', 'weight_reps', 'quads', 'barbell'), ('Goblet squat', 'weight_reps', 'quads', 'dumbbell'), ('Leg press', 'weight_reps', 'quads', 'machine'), ('Leg extension', 'weight_reps', 'quads', 'machine'), ('Bulgarian split squat', 'weight_reps', 'quads', 'dumbbell'), ('Walking lunge', 'weight_reps', 'quads', 'dumbbell'),
  ('Romanian deadlift', 'weight_reps', 'hamstrings', 'barbell'), ('Leg curl', 'weight_reps', 'hamstrings', 'machine'), ('Deadlift', 'weight_reps', 'hamstrings', 'barbell'),
  ('Hip thrust', 'weight_reps', 'glutes', 'barbell'), ('Glute bridge', 'weight_reps', 'glutes', 'barbell'), ('Cable kickback', 'weight_reps', 'glutes', 'cable'), ('Hip abduction', 'weight_reps', 'glutes', 'machine'),
  ('Calf raise', 'weight_reps', 'calves', 'machine'), ('Plank', 'time', 'core', 'bodyweight'), ('Side plank', 'time', 'core', 'bodyweight'), ('Hanging leg raise', 'reps', 'core', 'bodyweight'), ('Cable crunch', 'weight_reps', 'core', 'cable'),
  ('Treadmill', 'distance_time', 'cardio', 'machine'), ('Running outside', 'distance_time', 'cardio', ''), ('Cycling', 'distance_time', 'cardio', 'machine'), ('Rowing machine', 'distance_time', 'cardio', 'machine'), ('Stair climber', 'time', 'cardio', 'machine'), ('Skipping rope', 'time', 'cardio', ''),
  ('Kettlebell swing', 'weight_reps', 'full_body', 'kettlebell')
) AS x (name, measure, muscle, equipment);

CREATE OR REPLACE VIEW chronicle AS
  SELECT e.user_id, j.day, 'journal' AS source, e.id AS ref FROM journal_entries j JOIN entities e USING (id) WHERE e.deleted_at IS NULL
  UNION ALL SELECT e.user_id, v.day, 'event', e.id FROM events v JOIN entities e USING (id) WHERE e.deleted_at IS NULL
  UNION ALL SELECT t.user_id, ((t.completed_at AT TIME ZONE u.timezone) - make_interval(hours => u.day_starts_at))::date, 'task', t.id
            FROM tasks t JOIN users u ON u.id = t.user_id WHERE t.completed_at IS NOT NULL
  UNION ALL SELECT h.user_id, he.day, 'habit', h.id FROM habit_entries he JOIN habits h ON h.id = he.habit_id
  UNION ALL SELECT e.user_id, r.day, 'reading', r.id FROM reading_sessions r JOIN entities e ON e.id = r.book_id WHERE e.deleted_at IS NULL
  UNION ALL SELECT e.user_id, s.day, 'study', s.id FROM study_sessions s JOIN entities e ON e.id = s.topic_id WHERE e.deleted_at IS NULL
  UNION ALL SELECT w.user_id, w.day, 'workout', w.id FROM workouts w WHERE w.finished_at IS NOT NULL;
