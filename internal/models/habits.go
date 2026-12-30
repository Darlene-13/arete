package models

import (
	"context"
	"strings"
	"time"
	"uuid"

	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/postgres/db"
)

type Habit struct {
	db.ListHabitsRow
	Marked map[time.Time]bool
}

func (s *GoalModel) Habits(ctx context.Context, userID uuid.UUID, from, to time.Time) ([]Habit, error) {
	rows, err := s.store.ListHabits(ctx, userID)
	if err != nil {
		return nil, err
	}
	entries, err := s.store.ListHabitEntries(ctx, db.ListHabitEntriesParams{UserID: userID, FromDay: from, ToDay: to})
	if err != nil {
		return nil, err
	}
	out := make([]Habit, len(rows))
	index := map[uuid.UUID]int{}
	for i, r := range rows {
		out[i], index[r.ID] = Habit{ListHabitsRow: r, Marked: map[time.Time]bool{}}, i
	}
	for _, e := range entries {
		out[index[e.HabitID]].Marked[e.Day] = true
	}
	return out, nil
}

func (s *GoalModel) AddHabit(ctx context.Context, u Owner, name string, goalID *uuid.UUID) error {
	name = strings.TrimSpace(name)
	v := fault.Invalid{}
	shortText(v, "name", name, "Name the habit.")
	if err := v.Err(); err != nil {
		return err
	}
	return fault.Affected(s.store.InsertHabit(ctx, db.InsertHabitParams{UserID: u.ID, Name: name, StartedDay: u.Today(), GoalID: goalID}))
}

func (s *GoalModel) RenameHabit(ctx context.Context, userID, id uuid.UUID, name string) error {
	name = strings.TrimSpace(name)
	v := fault.Invalid{}
	shortText(v, "name", name, "Name the habit.")
	if err := v.Err(); err != nil {
		return err
	}
	return fault.Affected(s.store.RenameHabit(ctx, db.RenameHabitParams{ID: id, UserID: userID, Name: name}))
}

func (s *GoalModel) MarkHabit(ctx context.Context, u Owner, id uuid.UUID, day time.Time, done bool) error {
	if day.After(u.Today()) {
		return fault.Invalid{"day": "That day has not happened yet."}
	}
	if !done {
		_, err := s.store.UnmarkHabit(ctx, db.UnmarkHabitParams{HabitID: id, Day: day, UserID: u.ID})
		return err
	}
	_, err := s.store.MarkHabit(ctx, db.MarkHabitParams{HabitID: id, Day: day, UserID: u.ID})
	return err
}

func (s *GoalModel) ArchiveHabit(ctx context.Context, userID, id uuid.UUID, archived bool) error {
	return fault.Affected(s.store.SetHabitArchived(ctx, db.SetHabitArchivedParams{ID: id, UserID: userID, Archived: archived}))
}

func (s *GoalModel) DeleteHabit(ctx context.Context, userID, id uuid.UUID) error {
	return fault.Affected(s.store.DeleteHabit(ctx, db.DeleteHabitParams{ID: id, UserID: userID}))
}
