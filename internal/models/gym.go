package models

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/postgres"
	"github.com/Darlene-13/arete/internal/postgres/db"
)

const (
	MeasureWeightReps = "weight_reps"
	MeasureReps       = "reps"
	MeasureTime       = "time"
	MeasureDistance   = "distance_time"
	SetWarmup         = "warmup"
	workoutsPerPage   = 30
)

var (
	Measures    = []string{MeasureWeightReps, MeasureReps, MeasureTime, MeasureDistance}
	Muscles     = []string{"chest", "back", "shoulders", "biceps", "triceps", "quads", "hamstrings", "glutes", "calves", "core", "cardio", "full_body"}
	Equipment   = []string{"", "barbell", "dumbbell", "machine", "cable", "bodyweight", "kettlebell", "band"}
	SetKinds    = []string{"normal", SetWarmup, "drop", "failure"}
	errOpenOnly = fault.Invalid{"workout": "Finish or discard the workout you have open first."}
)

type GymModel struct{ store *postgres.Store }

func NewGymModel(store *postgres.Store) *GymModel { return &GymModel{store} }

func duplicate(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func found[T any](v T, err error) (T, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return v, fault.ErrNotFound
	}
	return v, err
}

type ExerciseInput struct{ Name, Measure, Muscle, Equipment, Notes string }

func (in *ExerciseInput) check() error {
	in.Name, in.Notes = strings.TrimSpace(in.Name), strings.TrimSpace(in.Notes)
	v := fault.Invalid{}
	v.Add(in.Name == "", "name", "Name the exercise.")
	v.Add(utf8.RuneCountInString(in.Name) > 80, "name", "Keep the name under 80 characters.")
	v.Add(!slices.Contains(Measures, in.Measure), "measure", "Choose what you record for it.")
	v.Add(!slices.Contains(Muscles, in.Muscle), "muscle", "Choose the main muscle.")
	v.Add(!slices.Contains(Equipment, in.Equipment), "equipment", "Choose the equipment.")
	v.Add(utf8.RuneCountInString(in.Notes) > 2000, "notes", "Keep the notes under 2,000 characters.")
	return v.Err()
}

func (s *GymModel) Exercises(ctx context.Context, userID uuid.UUID) ([]db.ListExercisesRow, error) {
	return s.store.ListExercises(ctx, userID)
}

func (s *GymModel) Exercise(ctx context.Context, userID, id uuid.UUID) (db.Exercise, error) {
	return found(s.store.GetExercise(ctx, db.GetExerciseParams{ID: id, UserID: userID}))
}

func (s *GymModel) AddExercise(ctx context.Context, userID uuid.UUID, in ExerciseInput) (uuid.UUID, error) {
	if err := in.check(); err != nil {
		return uuid.UUID{}, err
	}
	id, err := s.store.InsertExercise(ctx, db.InsertExerciseParams{UserID: userID, Name: in.Name, Measure: in.Measure, Muscle: in.Muscle, Equipment: in.Equipment, Notes: in.Notes})
	if duplicate(err) {
		return id, fault.Invalid{"name": "You already have an exercise called " + in.Name + "."}
	}
	return id, err
}

func (s *GymModel) UpdateExercise(ctx context.Context, userID, id uuid.UUID, in ExerciseInput) error {
	if err := in.check(); err != nil {
		return err
	}
	old, err := s.Exercise(ctx, userID, id)
	if err != nil {
		return err
	}
	if old.Measure != in.Measure {
		used, err := s.store.ExerciseHasSets(ctx, id)
		if err != nil {
			return err
		}
		if used {
			return fault.Invalid{"measure": "You’ve already logged sets for this, so what it records can’t change. Add a new exercise instead."}
		}
	}
	err = fault.Affected(s.store.UpdateExercise(ctx, db.UpdateExerciseParams{ID: id, UserID: userID, Name: in.Name, Measure: in.Measure, Muscle: in.Muscle, Equipment: in.Equipment, Notes: in.Notes}))
	if duplicate(err) {
		return fault.Invalid{"name": "You already have an exercise called " + in.Name + "."}
	}
	return err
}

func (s *GymModel) ArchiveExercise(ctx context.Context, userID, id uuid.UUID, archived bool) error {
	return fault.Affected(s.store.ArchiveExercise(ctx, db.ArchiveExerciseParams{ID: id, UserID: userID, Archived: archived}))
}

type Routine struct {
	db.Routine
	Exercises []db.ListRoutineExercisesRow
}

func (s *GymModel) Routines(ctx context.Context, userID uuid.UUID) ([]Routine, error) {
	list, err := s.store.ListRoutines(ctx, userID)
	if err != nil {
		return nil, err
	}
	rows, err := s.store.ListRoutineExercises(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]Routine, len(list))
	for i, r := range list {
		out[i].Routine = r
		for _, x := range rows {
			if x.RoutineID == r.ID {
				out[i].Exercises = append(out[i].Exercises, x)
			}
		}
	}
	return out, nil
}

func (s *GymModel) Routine(ctx context.Context, userID, id uuid.UUID) (Routine, error) {
	list, err := s.Routines(ctx, userID)
	if err != nil {
		return Routine{}, err
	}
	for _, r := range list {
		if r.ID == id {
			return r, nil
		}
	}
	return Routine{}, fault.ErrNotFound
}

func gymName(name, blank string) (string, error) {
	name = strings.TrimSpace(name)
	v := fault.Invalid{}
	v.Add(name == "", "name", blank)
	v.Add(utf8.RuneCountInString(name) > 80, "name", "Keep the name under 80 characters.")
	return name, v.Err()
}

func (s *GymModel) AddRoutine(ctx context.Context, userID uuid.UUID, name string) (uuid.UUID, error) {
	name, err := gymName(name, "Name the routine.")
	if err != nil {
		return uuid.UUID{}, err
	}
	return s.store.InsertRoutine(ctx, db.InsertRoutineParams{UserID: userID, Name: name})
}

func (s *GymModel) RenameRoutine(ctx context.Context, userID, id uuid.UUID, name string) error {
	name, err := gymName(name, "Name the routine.")
	if err != nil {
		return err
	}
	return fault.Affected(s.store.RenameRoutine(ctx, db.RenameRoutineParams{ID: id, UserID: userID, Name: name}))
}

func (s *GymModel) DeleteRoutine(ctx context.Context, userID, id uuid.UUID) error {
	return fault.Affected(s.store.DeleteRoutine(ctx, db.DeleteRoutineParams{ID: id, UserID: userID}))
}

func checkTarget(sets int, target string) (string, error) {
	target = strings.TrimSpace(target)
	v := fault.Invalid{}
	v.Add(sets < 1 || sets > 20, "sets", "Plan between 1 and 20 sets.")
	v.Add(utf8.RuneCountInString(target) > 40, "target", "Keep the target short, such as 8–12 reps.")
	return target, v.Err()
}

func (s *GymModel) AddToRoutine(ctx context.Context, userID, routine, exercise uuid.UUID, sets int, target string) error {
	target, err := checkTarget(sets, target)
	if err != nil {
		return err
	}
	return fault.Affected(s.store.AddRoutineExercise(ctx, db.AddRoutineExerciseParams{RoutineID: routine, UserID: userID, ExerciseID: exercise, Sets: int16(sets), Target: target}))
}

func (s *GymModel) UpdateInRoutine(ctx context.Context, userID, id uuid.UUID, sets int, target string) (uuid.UUID, error) {
	target, err := checkTarget(sets, target)
	if err != nil {
		return uuid.UUID{}, err
	}
	return found(s.store.UpdateRoutineExercise(ctx, db.UpdateRoutineExerciseParams{ID: id, UserID: userID, Sets: int16(sets), Target: target}))
}

func (s *GymModel) RaiseInRoutine(ctx context.Context, userID, id uuid.UUID) (uuid.UUID, error) {
	return found(s.store.RaiseRoutineExercise(ctx, db.RaiseRoutineExerciseParams{ID: id, UserID: userID}))
}

func (s *GymModel) RemoveFromRoutine(ctx context.Context, userID, id uuid.UUID) (uuid.UUID, error) {
	return found(s.store.DeleteRoutineExercise(ctx, db.DeleteRoutineExerciseParams{ID: id, UserID: userID}))
}

func (s *GymModel) OpenWorkout(ctx context.Context, userID uuid.UUID) (*db.Workout, error) {
	w, err := s.store.OpenWorkout(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &w, err
}

func (s *GymModel) StartWorkout(ctx context.Context, u Owner, routine *uuid.UUID) (id uuid.UUID, err error) {
	name := u.Today().Format("Monday") + " workout"
	err = s.store.InTx(ctx, func(q *db.Queries) error {
		if routine != nil {
			r, err := found(q.GetRoutine(ctx, db.GetRoutineParams{ID: *routine, UserID: u.ID}))
			if err != nil {
				return err
			}
			name = r.Name
		}
		if id, err = q.InsertWorkout(ctx, db.InsertWorkoutParams{UserID: u.ID, Name: name, Day: u.Today()}); err != nil || routine == nil {
			return err
		}
		return q.CopyRoutine(ctx, db.CopyRoutineParams{WorkoutID: id, RoutineID: *routine, UserID: u.ID})
	})
	if duplicate(err) {
		return id, errOpenOnly
	}
	return id, err
}

type WorkoutInput struct {
	Name, Notes string
	Day         time.Time
	Minutes     *int32
}

func (s *GymModel) UpdateWorkout(ctx context.Context, u Owner, id uuid.UUID, in WorkoutInput) error {
	name, err := gymName(in.Name, "Name the workout.")
	v := fault.Invalid{}
	if err != nil && !errors.As(err, &v) {
		return err
	}
	in.Notes = strings.TrimSpace(in.Notes)
	v.Add(in.Day.IsZero(), "day", "Choose the day.")
	v.Add(in.Day.After(u.Today()), "day", "That day has not happened yet.")
	v.Add(utf8.RuneCountInString(in.Notes) > 5000, "notes", "Keep the notes under 5,000 characters.")
	v.Add(in.Minutes != nil && (*in.Minutes < 1 || *in.Minutes > 1440), "minutes", "Enter between 1 and 1,440 minutes.")
	if err := v.Err(); err != nil {
		return err
	}
	var minutes *int16
	if in.Minutes != nil {
		m := int16(*in.Minutes)
		minutes = &m
	}
	return fault.Affected(s.store.UpdateWorkout(ctx, db.UpdateWorkoutParams{ID: id, UserID: u.ID, Name: name, Day: in.Day, Notes: in.Notes, Minutes: minutes}))
}

func (s *GymModel) FinishWorkout(ctx context.Context, userID, id uuid.UUID) error {
	return s.store.InTx(ctx, func(q *db.Queries) error {
		w, err := found(q.GetWorkout(ctx, db.GetWorkoutParams{ID: id, UserID: userID}))
		if err != nil || w.FinishedAt != nil {
			return err
		}
		sets, err := q.ListSets(ctx, db.ListSetsParams{UserID: userID, WorkoutID: &id})
		if err != nil {
			return err
		}
		if len(sets) == 0 {
			return fault.Invalid{"sets": "Log at least one set, or discard this workout."}
		}
		if err := q.DropEmptyExercises(ctx, id); err != nil {
			return err
		}
		minutes := w.Minutes
		if minutes == nil {
			if took := int(sets[len(sets)-1].CreatedAt.Sub(w.StartedAt).Minutes()) + 1; took <= 360 {
				m := int16(took)
				minutes = &m
			}
		}
		return fault.Affected(q.FinishWorkout(ctx, db.FinishWorkoutParams{ID: id, UserID: userID, Minutes: minutes}))
	})
}

func (s *GymModel) DeleteWorkout(ctx context.Context, userID, id uuid.UUID) error {
	return fault.Affected(s.store.DeleteWorkout(ctx, db.DeleteWorkoutParams{ID: id, UserID: userID}))
}

func (s *GymModel) AddToWorkout(ctx context.Context, userID, workout, exercise uuid.UUID) error {
	return fault.Affected(s.store.AddWorkoutExercise(ctx, db.AddWorkoutExerciseParams{WorkoutID: workout, UserID: userID, ExerciseID: exercise}))
}

func (s *GymModel) RemoveFromWorkout(ctx context.Context, userID, id uuid.UUID) (uuid.UUID, error) {
	return found(s.store.DeleteWorkoutExercise(ctx, db.DeleteWorkoutExerciseParams{ID: id, UserID: userID}))
}

type SetInput struct {
	Kind                         string
	Grams, Reps, Seconds, Metres *int32
}

func (in *SetInput) check(measure string) error {
	v := fault.Invalid{}
	v.Add(!slices.Contains(SetKinds, in.Kind), "kind", "Choose the kind of set.")
	v.Add(in.Grams != nil && (*in.Grams < 0 || *in.Grams > 1_000_000), "weight", "Enter a weight between 0 and 1,000 kg.")
	v.Add(in.Reps != nil && (*in.Reps < 1 || *in.Reps > 1000), "reps", "Enter between 1 and 1,000 reps.")
	v.Add(in.Seconds != nil && (*in.Seconds < 1 || *in.Seconds > 86400), "time", "Enter a time under 24 hours.")
	v.Add(in.Metres != nil && (*in.Metres < 1 || *in.Metres > 1_000_000), "distance", "Enter a distance under 1,000 km.")
	switch measure {
	case MeasureWeightReps:
		v.Add(in.Grams == nil, "weight", "Enter the weight. Use 0 for none.")
		v.Add(in.Reps == nil, "reps", "Enter the reps.")
		in.Seconds, in.Metres = nil, nil
	case MeasureReps:
		v.Add(in.Reps == nil, "reps", "Enter the reps.")
		in.Seconds, in.Metres = nil, nil
	case MeasureTime:
		v.Add(in.Seconds == nil, "time", "Enter the time.")
		in.Grams, in.Reps, in.Metres = nil, nil, nil
	case MeasureDistance:
		v.Add(in.Metres == nil && in.Seconds == nil, "distance", "Enter a distance or a time.")
		in.Grams, in.Reps = nil, nil
	}
	return v.Err()
}

func (s *GymModel) AddSet(ctx context.Context, userID, workoutExercise uuid.UUID, in SetInput) (workout uuid.UUID, err error) {
	we, err := found(s.store.GetWorkoutExercise(ctx, db.GetWorkoutExerciseParams{ID: workoutExercise, UserID: userID}))
	if err != nil {
		return workout, err
	}
	if err := in.check(we.Measure); err != nil {
		return we.WorkoutID, err
	}
	return we.WorkoutID, s.store.InsertSet(ctx, db.InsertSetParams{WorkoutExerciseID: we.ID, Kind: in.Kind, Grams: in.Grams, Reps: in.Reps, Seconds: in.Seconds, Metres: in.Metres})
}

func (s *GymModel) DeleteSet(ctx context.Context, userID, id uuid.UUID) (uuid.UUID, error) {
	exercise, err := found(s.store.DeleteSet(ctx, db.DeleteSetParams{ID: id, UserID: userID}))
	if err != nil {
		return exercise, err
	}
	we, err := found(s.store.GetWorkoutExercise(ctx, db.GetWorkoutExerciseParams{ID: exercise, UserID: userID}))
	return we.WorkoutID, err
}

func (s *GymModel) Workouts(ctx context.Context, userID uuid.UUID, page int) (list []db.ListWorkoutsRow, more bool, err error) {
	list, err = s.store.ListWorkouts(ctx, db.ListWorkoutsParams{UserID: userID, PageSize: workoutsPerPage + 1, PageStart: int32(page) * workoutsPerPage})
	if len(list) > workoutsPerPage {
		return list[:workoutsPerPage], true, err
	}
	return list, false, err
}

func (s *GymModel) BodyWeights(ctx context.Context, userID uuid.UUID) ([]db.ListBodyWeightsRow, error) {
	return s.store.ListBodyWeights(ctx, userID)
}

func (s *GymModel) SaveBodyWeight(ctx context.Context, u Owner, day time.Time, grams *int32) error {
	v := fault.Invalid{}
	v.Add(day.IsZero(), "day", "Choose the day.")
	v.Add(day.After(u.Today()), "day", "That day has not happened yet.")
	v.Add(grams == nil || *grams < 20_000 || *grams > 400_000, "weight", "Enter a weight between 20 and 400 kg.")
	if err := v.Err(); err != nil {
		return err
	}
	return s.store.SaveBodyWeight(ctx, db.SaveBodyWeightParams{UserID: u.ID, Day: day, Grams: *grams})
}

func (s *GymModel) DeleteBodyWeight(ctx context.Context, userID uuid.UUID, day time.Time) error {
	return fault.Affected(s.store.DeleteBodyWeight(ctx, db.DeleteBodyWeightParams{UserID: userID, Day: day}))
}
