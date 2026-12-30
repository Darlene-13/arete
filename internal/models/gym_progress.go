package models

import (
	"context"
	"time"
	"uuid"

	"github.com/Darlene-13/arete/internal/postgres/db"
)

type GymSet = db.ListSetsRow

const maxEstimateReps = 12

func EstimatedMax(grams, reps *int32) int {
	if grams == nil || reps == nil || *grams == 0 || *reps < 1 || *reps > maxEstimateReps {
		return 0
	}
	if *reps == 1 {
		return int(*grams)
	}
	return int(*grams) * (30 + int(*reps)) / 30
}

func setVolume(s GymSet) int64 {
	if s.Kind == SetWarmup || s.Measure != MeasureWeightReps || s.Grams == nil || s.Reps == nil {
		return 0
	}
	return int64(*s.Grams) * int64(*s.Reps)
}

type Best struct{ Grams, Max, Reps, Seconds, Metres int }

func value(n *int32) int {
	if n == nil {
		return 0
	}
	return int(*n)
}

func (b *Best) take(s GymSet) (records []string) {
	if s.Kind == SetWarmup {
		return nil
	}
	better := func(best *int, n int, name string) {
		if n > *best {
			if *best > 0 {
				records = append(records, name)
			}
			*best = n
		}
	}
	switch s.Measure {
	case MeasureWeightReps:
		better(&b.Grams, value(s.Grams), "Heaviest yet")
		better(&b.Max, EstimatedMax(s.Grams, s.Reps), "Best estimated max")
		b.Reps = max(b.Reps, value(s.Reps))
	case MeasureReps:
		better(&b.Reps, value(s.Reps), "Most reps yet")
		better(&b.Grams, value(s.Grams), "Most added weight")
	case MeasureTime:
		better(&b.Seconds, value(s.Seconds), "Longest yet")
	case MeasureDistance:
		better(&b.Metres, value(s.Metres), "Furthest yet")
		b.Seconds = max(b.Seconds, value(s.Seconds))
	}
	return records
}

type GymSession struct {
	Workout uuid.UUID
	Day     time.Time
	Sets    []GymSet
	Best    Best
	Volume  int64
}

type LoggedSet struct {
	GymSet
	Records []string
}

type WorkoutExercise struct {
	db.ListWorkoutExercisesRow
	Sets     []LoggedSet
	Previous []GymSet
	LastDay  *time.Time
}

type Workout struct {
	db.Workout
	Exercises []WorkoutExercise
	Volume    int64
	SetCount  int
	Records   int
}

func sessionsOf(sets []GymSet) (out []GymSession) {
	for _, s := range sets {
		if n := len(out); n == 0 || out[n-1].Workout != s.WorkoutID {
			out = append(out, GymSession{Workout: s.WorkoutID, Day: s.Day})
		}
		last := &out[len(out)-1]
		last.Sets = append(last.Sets, s)
		last.Best.take(s)
		last.Volume += setVolume(s)
	}
	return out
}

func recordsBy(sets []GymSet) map[uuid.UUID][]string {
	best, out := map[uuid.UUID]*Best{}, map[uuid.UUID][]string{}
	for _, s := range sets {
		if best[s.ExerciseID] == nil {
			best[s.ExerciseID] = &Best{}
		}
		if r := best[s.ExerciseID].take(s); len(r) > 0 {
			out[s.ID] = r
		}
	}
	return out
}

func (s *GymModel) Workout(ctx context.Context, userID, id uuid.UUID) (w Workout, err error) {
	if w.Workout, err = found(s.store.GetWorkout(ctx, db.GetWorkoutParams{ID: id, UserID: userID})); err != nil {
		return w, err
	}
	rows, err := s.store.ListWorkoutExercises(ctx, db.ListWorkoutExercisesParams{WorkoutID: id, UserID: userID})
	if err != nil || len(rows) == 0 {
		return w, err
	}
	ids := make([]uuid.UUID, len(rows))
	for i, r := range rows {
		ids[i] = r.ExerciseID
	}
	sets, err := s.store.ListSets(ctx, db.ListSetsParams{UserID: userID, ExerciseIds: ids})
	if err != nil {
		return w, err
	}
	records := recordsBy(sets)
	for _, r := range rows {
		x := WorkoutExercise{ListWorkoutExercisesRow: r}
		var before []GymSet
		reached := false
		for _, set := range sets {
			reached = reached || set.WorkoutID == id
			switch {
			case set.WorkoutExerciseID == r.ID:
				x.Sets = append(x.Sets, LoggedSet{set, records[set.ID]})
				w.Volume += setVolume(set)
				if set.Kind != SetWarmup {
					w.SetCount++
				}
				if len(records[set.ID]) > 0 {
					w.Records++
				}
			case set.ExerciseID == r.ExerciseID && set.WorkoutID != id && !reached && !startsAfter(set, w.Workout):
				before = append(before, set)
			}
		}
		if past := sessionsOf(before); len(past) > 0 {
			last := past[len(past)-1]
			x.Previous, x.LastDay = last.Sets, &last.Day
		}
		w.Exercises = append(w.Exercises, x)
	}
	return w, nil
}

func startsAfter(s GymSet, w db.Workout) bool {
	return s.Day.After(w.Day) || (s.Day.Equal(w.Day) && s.StartedAt.After(w.StartedAt))
}

type ExerciseProgress struct {
	Sessions []GymSession
	Best     Best
}

func (s *GymModel) Progress(ctx context.Context, userID, exercise uuid.UUID) (p ExerciseProgress, err error) {
	sets, err := s.store.ListSets(ctx, db.ListSetsParams{UserID: userID, ExerciseIds: []uuid.UUID{exercise}})
	for _, set := range sets {
		p.Best.take(set)
	}
	p.Sessions = sessionsOf(sets)
	return p, err
}

type GymWeek struct {
	Start    time.Time
	Workouts int
	Minutes  int
	Sets     int
	Volume   int64
}

type GymSummary struct {
	Weeks   []GymWeek
	Muscles map[string]int
}

func WeekStart(d time.Time) time.Time { return d.AddDate(0, 0, -((int(d.Weekday()) + 6) % 7)) }

func (s *GymModel) Summary(ctx context.Context, u Owner, weeks int) (out GymSummary, err error) {
	this := WeekStart(u.Today())
	from := this.AddDate(0, 0, -7*(weeks-1))
	out.Muscles = map[string]int{}
	for i := range weeks {
		out.Weeks = append(out.Weeks, GymWeek{Start: from.AddDate(0, 0, 7*i)})
	}
	week := func(day time.Time) *GymWeek {
		return &out.Weeks[min(weeks-1, max(0, int(day.Sub(from).Hours()/24)/7))]
	}
	days, err := s.store.ListWorkoutDays(ctx, db.ListWorkoutDaysParams{UserID: u.ID, Day: from})
	if err != nil {
		return out, err
	}
	for _, d := range days {
		w := week(d.Day)
		w.Workouts++
		w.Minutes += int(d.Minutes)
	}
	sets, err := s.store.ListSets(ctx, db.ListSetsParams{UserID: u.ID, FromDay: &from})
	for _, set := range sets {
		if !set.Finished || set.Kind == SetWarmup {
			continue
		}
		w := week(set.Day)
		w.Sets++
		w.Volume += setVolume(set)
		if w.Start.Equal(this) {
			out.Muscles[set.Muscle]++
		}
	}
	return out, err
}
