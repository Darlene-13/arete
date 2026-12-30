package models

import (
	"context"
	"errors"
	"testing"
	"uuid"

	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/testsupport"
)

func n32(n int32) *int32 { return &n }

func TestEstimatedMax(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		grams, reps *int32
		want        int
	}{{n32(100000), n32(1), 100000}, {n32(60000), n32(10), 80000}, {n32(60000), n32(13), 0}, {n32(0), n32(5), 0}, {nil, n32(5), 0}} {
		if got := EstimatedMax(c.grams, c.reps); got != c.want {
			t.Errorf("got %d, want %d", got, c.want)
		}
	}
}

func TestWorkoutFromRoutineToRecords(t *testing.T) {
	t.Parallel()
	store, ctx := testsupport.Open(t), context.Background()
	u, err := NewOwnerModel(store).Current(ctx)
	if err != nil {
		t.Fatal(err)
	}
	s := NewGymModel(store)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	squat, err := s.AddExercise(ctx, u.ID, ExerciseInput{Name: "Test squat", Measure: MeasureWeightReps, Muscle: "quads"})
	must(err)
	plank, err := s.AddExercise(ctx, u.ID, ExerciseInput{Name: "Test plank", Measure: MeasureTime, Muscle: "core"})
	must(err)
	if _, err := s.AddExercise(ctx, u.ID, ExerciseInput{Name: "test SQUAT", Measure: MeasureReps, Muscle: "quads"}); !errors.As(err, &fault.Invalid{}) {
		t.Fatal(err)
	}
	routine, err := s.AddRoutine(ctx, u.ID, "Leg day")
	must(err)
	must(s.AddToRoutine(ctx, u.ID, routine, plank, 2, ""))
	must(s.AddToRoutine(ctx, u.ID, routine, squat, 3, "8–12 reps"))
	r, err := s.Routine(ctx, u.ID, routine)
	must(err)
	_, err = s.RaiseInRoutine(ctx, u.ID, r.Exercises[1].ID)
	must(err)

	begin := func() (uuid.UUID, Workout) {
		t.Helper()
		id, err := s.StartWorkout(ctx, u, &routine)
		must(err)
		w, err := s.Workout(ctx, u.ID, id)
		must(err)
		return id, w
	}
	log := func(x uuid.UUID, kind string, grams, reps int32) {
		t.Helper()
		_, err := s.AddSet(ctx, u.ID, x, SetInput{Kind: kind, Grams: &grams, Reps: &reps})
		must(err)
	}
	first, w := begin()
	if w.Exercises[0].Name != "Test squat" || w.Exercises[0].Target != "8–12 reps" {
		t.Fatalf("%+v", w.Exercises)
	}
	if _, err := s.StartWorkout(ctx, u, nil); !errors.As(err, &fault.Invalid{}) {
		t.Fatal("two workouts open at once", err)
	}
	if err := s.FinishWorkout(ctx, u.ID, first); !errors.As(err, &fault.Invalid{}) {
		t.Fatal("finished with no sets", err)
	}
	if _, err := s.AddSet(ctx, u.ID, w.Exercises[0].ID, SetInput{Kind: "normal", Reps: n32(5)}); !errors.As(err, &fault.Invalid{}) {
		t.Fatal("logged without a weight", err)
	}
	log(w.Exercises[0].ID, SetWarmup, 90000, 5)
	log(w.Exercises[0].ID, "normal", 50000, 10)
	must(s.FinishWorkout(ctx, u.ID, first))

	second, w := begin()
	if len(w.Exercises[0].Previous) != 2 || len(w.Exercises[1].Previous) != 0 {
		t.Fatalf("%+v", w.Exercises)
	}
	log(w.Exercises[0].ID, "normal", 50000, 10)
	log(w.Exercises[0].ID, "normal", 55000, 8)
	must(s.FinishWorkout(ctx, u.ID, second))
	w, err = s.Workout(ctx, u.ID, second)
	must(err)
	if len(w.Exercises) != 1 || w.SetCount != 2 || w.Volume != 50000*10+55000*8 || w.Records != 1 || len(w.Exercises[0].Sets[1].Records) != 2 {
		t.Fatalf("%+v", w)
	}
	p, err := s.Progress(ctx, u.ID, squat)
	must(err)
	if len(p.Sessions) != 2 || p.Best.Grams != 55000 {
		t.Fatalf("%+v", p)
	}
	sum, err := s.Summary(ctx, u, 12)
	must(err)
	if last := sum.Weeks[11]; last.Workouts != 2 || last.Sets != 3 || sum.Muscles["quads"] != 3 {
		t.Fatalf("%+v", sum)
	}
	if err := s.UpdateExercise(ctx, u.ID, squat, ExerciseInput{Name: "Test squat", Measure: MeasureTime, Muscle: "quads"}); !errors.As(err, &fault.Invalid{}) {
		t.Fatal("changed what a used exercise records", err)
	}
}
