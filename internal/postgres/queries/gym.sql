-- name: ListExercises :many
SELECT x.*, (SELECT coalesce(max(w.day), '0001-01-01')::date FROM workout_exercises we JOIN workouts w ON w.id = we.workout_id
  WHERE we.exercise_id = x.id AND EXISTS (SELECT 1 FROM workout_sets s WHERE s.workout_exercise_id = we.id)) AS last_day
FROM exercises x WHERE x.user_id = $1 ORDER BY lower(x.name);

-- name: GetExercise :one
SELECT * FROM exercises WHERE id = $1 AND user_id = $2;

-- name: InsertExercise :one
INSERT INTO exercises (user_id, name, measure, muscle, equipment, notes) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id;

-- name: UpdateExercise :execrows
UPDATE exercises x SET name = sqlc.arg(name), muscle = sqlc.arg(muscle), equipment = sqlc.arg(equipment), notes = sqlc.arg(notes), measure = sqlc.arg(measure)
WHERE x.id = sqlc.arg(id) AND x.user_id = sqlc.arg(user_id);

-- name: ExerciseHasSets :one
SELECT EXISTS (SELECT 1 FROM workout_exercises we JOIN workout_sets s ON s.workout_exercise_id = we.id WHERE we.exercise_id = $1);

-- name: ArchiveExercise :execrows
UPDATE exercises SET archived_at = CASE WHEN sqlc.arg(archived)::bool THEN now() END WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id);

-- name: ListRoutines :many
SELECT * FROM routines WHERE user_id = $1 ORDER BY created_at, id;

-- name: GetRoutine :one
SELECT * FROM routines WHERE id = $1 AND user_id = $2;

-- name: InsertRoutine :one
INSERT INTO routines (user_id, name) VALUES ($1, $2) RETURNING id;

-- name: RenameRoutine :execrows
UPDATE routines SET name = $3 WHERE id = $1 AND user_id = $2;

-- name: DeleteRoutine :execrows
DELETE FROM routines WHERE id = $1 AND user_id = $2;

-- name: ListRoutineExercises :many
SELECT re.*, x.name, x.measure, x.muscle FROM routine_exercises re JOIN routines r ON r.id = re.routine_id JOIN exercises x ON x.id = re.exercise_id
WHERE r.user_id = $1 ORDER BY re.routine_id, re.position, re.id;

-- name: AddRoutineExercise :execrows
INSERT INTO routine_exercises (routine_id, exercise_id, position, sets, target)
SELECT r.id, x.id, (SELECT coalesce(max(o.position), 0) + 1 FROM routine_exercises o WHERE o.routine_id = r.id), sqlc.arg(sets), sqlc.arg(target)
FROM routines r JOIN exercises x ON x.user_id = r.user_id WHERE r.id = sqlc.arg(routine_id) AND r.user_id = sqlc.arg(user_id) AND x.id = sqlc.arg(exercise_id);

-- name: UpdateRoutineExercise :one
UPDATE routine_exercises re SET sets = sqlc.arg(sets), target = sqlc.arg(target) FROM routines r
WHERE re.id = sqlc.arg(id) AND r.id = re.routine_id AND r.user_id = sqlc.arg(user_id) RETURNING re.routine_id;

-- name: RaiseRoutineExercise :one
WITH me AS (SELECT re.id, re.routine_id, re.position FROM routine_exercises re JOIN routines r ON r.id = re.routine_id WHERE re.id = sqlc.arg(id) AND r.user_id = sqlc.arg(user_id)),
above AS (SELECT o.id, o.position FROM routine_exercises o JOIN me ON me.routine_id = o.routine_id AND o.position < me.position ORDER BY o.position DESC LIMIT 1),
swapped AS (UPDATE routine_exercises t SET position = CASE WHEN t.id = me.id THEN above.position ELSE me.position END FROM me, above WHERE t.id IN (me.id, above.id))
SELECT routine_id FROM me;

-- name: DeleteRoutineExercise :one
DELETE FROM routine_exercises re USING routines r WHERE re.id = $1 AND r.id = re.routine_id AND r.user_id = $2 RETURNING re.routine_id;

-- name: OpenWorkout :one
SELECT * FROM workouts WHERE user_id = $1 AND finished_at IS NULL;

-- name: GetWorkout :one
SELECT * FROM workouts WHERE id = $1 AND user_id = $2;

-- name: InsertWorkout :one
INSERT INTO workouts (user_id, name, day) VALUES ($1, $2, $3) RETURNING id;

-- name: CopyRoutine :exec
INSERT INTO workout_exercises (workout_id, exercise_id, position, sets, target)
SELECT sqlc.arg(workout_id)::uuid, re.exercise_id, re.position, re.sets, re.target FROM routine_exercises re JOIN routines r ON r.id = re.routine_id
WHERE r.id = sqlc.arg(routine_id) AND r.user_id = sqlc.arg(user_id);

-- name: UpdateWorkout :execrows
UPDATE workouts SET name = sqlc.arg(name), day = sqlc.arg(day), notes = sqlc.arg(notes), minutes = sqlc.narg(minutes) WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id);

-- name: DropEmptyExercises :exec
DELETE FROM workout_exercises we WHERE we.workout_id = $1 AND NOT EXISTS (SELECT 1 FROM workout_sets s WHERE s.workout_exercise_id = we.id);

-- name: FinishWorkout :execrows
UPDATE workouts SET finished_at = now(), minutes = sqlc.arg(minutes) WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id) AND finished_at IS NULL;

-- name: DeleteWorkout :execrows
DELETE FROM workouts WHERE id = $1 AND user_id = $2;

-- name: AddWorkoutExercise :execrows
INSERT INTO workout_exercises (workout_id, exercise_id, position)
SELECT w.id, x.id, (SELECT coalesce(max(o.position), 0) + 1 FROM workout_exercises o WHERE o.workout_id = w.id)
FROM workouts w JOIN exercises x ON x.user_id = w.user_id WHERE w.id = sqlc.arg(workout_id) AND w.user_id = sqlc.arg(user_id) AND x.id = sqlc.arg(exercise_id);

-- name: GetWorkoutExercise :one
SELECT we.*, x.measure FROM workout_exercises we JOIN workouts w ON w.id = we.workout_id JOIN exercises x ON x.id = we.exercise_id WHERE we.id = $1 AND w.user_id = $2;

-- name: DeleteWorkoutExercise :one
DELETE FROM workout_exercises we USING workouts w WHERE we.id = $1 AND w.id = we.workout_id AND w.user_id = $2 RETURNING we.workout_id;

-- name: ListWorkoutExercises :many
SELECT we.*, x.name, x.measure, x.muscle, x.notes FROM workout_exercises we JOIN exercises x ON x.id = we.exercise_id JOIN workouts w ON w.id = we.workout_id
WHERE we.workout_id = $1 AND w.user_id = $2 ORDER BY we.position, we.id;

-- name: InsertSet :exec
INSERT INTO workout_sets (workout_exercise_id, kind, grams, reps, seconds, metres) VALUES ($1, $2, $3, $4, $5, $6);

-- name: DeleteSet :one
DELETE FROM workout_sets s WHERE s.id = $1 AND s.workout_exercise_id IN
  (SELECT we.id FROM workout_exercises we JOIN workouts w ON w.id = we.workout_id WHERE w.user_id = $2) RETURNING s.workout_exercise_id;

-- name: ListSets :many
SELECT s.*, we.exercise_id, we.workout_id, x.muscle, x.measure, w.day, w.started_at, (w.finished_at IS NOT NULL)::bool AS finished
FROM workout_sets s JOIN workout_exercises we ON we.id = s.workout_exercise_id JOIN workouts w ON w.id = we.workout_id JOIN exercises x ON x.id = we.exercise_id
WHERE w.user_id = sqlc.arg(user_id)
  AND (sqlc.narg(from_day)::date IS NULL OR w.day >= sqlc.narg(from_day))
  AND (sqlc.narg(workout_id)::uuid IS NULL OR we.workout_id = sqlc.narg(workout_id))
  AND (sqlc.narg(exercise_ids)::uuid[] IS NULL OR we.exercise_id = ANY(sqlc.narg(exercise_ids)))
ORDER BY w.day, w.started_at, w.id, we.position, s.created_at, s.id;

-- name: ListWorkouts :many
SELECT w.*, (SELECT count(*) FROM workout_exercises we WHERE we.workout_id = w.id) AS exercises,
  (SELECT count(*) FROM workout_sets s JOIN workout_exercises we ON we.id = s.workout_exercise_id WHERE we.workout_id = w.id AND s.kind <> 'warmup') AS sets,
  (SELECT coalesce(sum(s.grams::bigint * s.reps), 0)::bigint FROM workout_sets s JOIN workout_exercises we ON we.id = s.workout_exercise_id JOIN exercises x ON x.id = we.exercise_id
   WHERE we.workout_id = w.id AND s.kind <> 'warmup' AND x.measure = 'weight_reps') AS volume
FROM workouts w WHERE w.user_id = sqlc.arg(user_id) AND w.finished_at IS NOT NULL
  AND (sqlc.narg(day)::date IS NULL OR w.day = sqlc.narg(day))
ORDER BY w.day DESC, w.started_at DESC LIMIT sqlc.arg(page_size)::int OFFSET sqlc.arg(page_start)::int;

-- name: ListWorkoutDays :many
SELECT day, coalesce(minutes, 0)::int AS minutes FROM workouts WHERE user_id = $1 AND finished_at IS NOT NULL AND day >= $2 ORDER BY day;

-- name: ListBodyWeights :many
SELECT day, grams FROM body_weights WHERE user_id = $1 ORDER BY day;

-- name: SaveBodyWeight :exec
INSERT INTO body_weights (user_id, day, grams) VALUES ($1, $2, $3) ON CONFLICT (user_id, day) DO UPDATE SET grams = excluded.grams;

-- name: DeleteBodyWeight :execrows
DELETE FROM body_weights WHERE user_id = $1 AND day = $2;
