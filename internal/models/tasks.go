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

	"github.com/Darlene-13/arete/internal/civil"
	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/postgres/db"
)

const (
	donePageSize = 50
	maxNotes     = 10_000
)

var TaskRepeats = []string{"", "daily", "weekdays", "weekly", "monthly"}

type Task = db.GetTaskRow

type TaskInput struct {
	Title, Notes string
	Due          *time.Time
	Minute       *int16
	GoalID       *uuid.UUID
	CategoryID   *uuid.UUID
	Category     string
	Starred      bool
	Repeats      string
	Priority     *time.Time
	monthDay     *int16
}

func (in *TaskInput) check(today time.Time) error {
	in.Title, in.Notes, in.Category = strings.TrimSpace(in.Title), strings.TrimSpace(in.Notes), strings.TrimSpace(in.Category)
	v := fault.Invalid{}
	shortText(v, "title", in.Title, "Describe the task.")
	v.Add(utf8.RuneCountInString(in.Notes) > maxNotes, "notes", "Keep the description under 10,000 characters.")
	v.Add(!slices.Contains(TaskRepeats, in.Repeats), "repeats", "Choose how often it repeats.")
	v.Add(in.Minute != nil && (*in.Minute < 0 || *in.Minute > 1439), "time", "Enter a time between 00:00 and 23:59.")
	if in.Category != "" {
		checkCategory(v, in.Category)
	}
	if in.Due == nil && (in.Minute != nil || in.Repeats != "") {
		in.Due = &today
	}
	if in.Due != nil {
		in.Priority = nil
	}
	in.monthDay = nil
	if in.Repeats == "monthly" {
		day := int16(in.Due.Day())
		in.monthDay = &day
	}
	return v.Err()
}

func checkCategory(v fault.Invalid, name string) {
	v.Add(name == "", "name", "Name the category.")
	v.Add(utf8.RuneCountInString(name) > 40, "name", "Keep the category under 40 characters.")
}

func (s *GoalModel) AddTask(ctx context.Context, u Owner, in TaskInput) (TaskInput, error) {
	if err := in.check(u.Today()); err != nil {
		return in, err
	}
	return in, s.store.InTx(ctx, func(q *db.Queries) error {
		if in.Category != "" && in.CategoryID == nil {
			id, err := q.AddTaskCategory(ctx, db.AddTaskCategoryParams{UserID: u.ID, Name: in.Category})
			if err != nil {
				return err
			}
			in.CategoryID = &id
		}
		_, err := ownerOf(q.InsertTask(ctx, db.InsertTaskParams{UserID: u.ID, Title: in.Title, Notes: in.Notes, DueDay: in.Due, AtMinute: in.Minute, GoalID: in.GoalID,
			PriorityDay: in.Priority, CategoryID: in.CategoryID, Starred: in.Starred, Repeats: in.Repeats, MonthDay: in.monthDay}))
		return err
	})
}

func (s *GoalModel) UpdateTask(ctx context.Context, u Owner, id uuid.UUID, in TaskInput) error {
	old, err := s.Task(ctx, u.ID, id)
	if err != nil {
		return err
	}
	if err := in.check(u.Today()); err != nil {
		return err
	}
	if in.Repeats == "monthly" && old.MonthDay != nil && old.DueDay != nil && in.Due.Equal(*old.DueDay) {
		in.monthDay = old.MonthDay
	}
	return fault.Affected(s.store.UpdateTask(ctx, db.UpdateTaskParams{ID: id, UserID: u.ID, Title: in.Title, Notes: in.Notes, DueDay: in.Due, AtMinute: in.Minute,
		GoalID: in.GoalID, CategoryID: in.CategoryID, Starred: in.Starred, Repeats: in.Repeats, MonthDay: in.monthDay}))
}

func (s *GoalModel) Task(ctx context.Context, userID, id uuid.UUID) (Task, error) {
	t, err := s.store.GetTask(ctx, db.GetTaskParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return t, fault.ErrNotFound
	}
	return t, err
}

func NextRepeat(repeats string, due, today time.Time, monthDay int) time.Time {
	from := due
	if today.After(from) {
		from = today
	}
	switch repeats {
	case "weekdays":
		next := from.AddDate(0, 0, 1)
		for next.Weekday() == time.Saturday || next.Weekday() == time.Sunday {
			next = next.AddDate(0, 0, 1)
		}
		return next
	case "weekly":
		next := due.AddDate(0, 0, 7)
		for !next.After(today) {
			next = next.AddDate(0, 0, 7)
		}
		return next
	case "monthly":
		for month := civil.MonthStart(due).AddDate(0, 1, 0); ; month = month.AddDate(0, 1, 0) {
			last := month.AddDate(0, 1, -1).Day()
			if next := civil.Date(month.Year(), month.Month(), min(monthDay, last)); next.After(today) {
				return next
			}
		}
	}
	return from.AddDate(0, 0, 1)
}

func (s *GoalModel) FinishTask(ctx context.Context, u Owner, id uuid.UUID) (next *time.Time, err error) {
	err = s.store.InTx(ctx, func(q *db.Queries) error {
		t, err := q.FinishTask(ctx, db.FinishTaskParams{ID: id, UserID: u.ID})
		if errors.Is(err, pgx.ErrNoRows) {
			_, err := ownerOfTask(q.GetTask(ctx, db.GetTaskParams{ID: id, UserID: u.ID}))
			return err
		}
		if err != nil || t.Repeats == "" || t.DueDay == nil {
			return err
		}
		monthDay := t.DueDay.Day()
		if t.MonthDay != nil {
			monthDay = int(*t.MonthDay)
		}
		day := NextRepeat(t.Repeats, *t.DueDay, u.Today(), monthDay)
		next = &day
		goal := t.GoalID
		if goal != nil {
			if _, err := q.GetGoal(ctx, db.GetGoalParams{ID: *goal, UserID: u.ID}); errors.Is(err, pgx.ErrNoRows) {
				goal = nil
			} else if err != nil {
				return err
			}
		}
		_, err = q.InsertTask(ctx, db.InsertTaskParams{UserID: u.ID, Title: t.Title, Notes: t.Notes, DueDay: next, AtMinute: t.AtMinute, GoalID: goal,
			CategoryID: t.CategoryID, Starred: t.Starred, Repeats: t.Repeats, MonthDay: t.MonthDay, FollowsID: &t.ID})
		return err
	})
	return next, err
}

func ownerOfTask(t Task, err error) (Task, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return t, fault.ErrNotFound
	}
	return t, err
}

func (s *GoalModel) ReopenTask(ctx context.Context, userID, id uuid.UUID) error {
	return s.store.InTx(ctx, func(q *db.Queries) error {
		n, err := q.ReopenTask(ctx, db.ReopenTaskParams{ID: id, UserID: userID})
		if err != nil {
			return err
		}
		if n == 0 {
			_, err := ownerOfTask(q.GetTask(ctx, db.GetTaskParams{ID: id, UserID: userID}))
			return err
		}
		return q.DropFollowingTask(ctx, db.DropFollowingTaskParams{FollowsID: &id, UserID: userID})
	})
}

func (s *GoalModel) SetTaskPriority(ctx context.Context, userID, id uuid.UUID, day *time.Time) error {
	return fault.Affected(s.store.SetTaskPriority(ctx, db.SetTaskPriorityParams{ID: id, UserID: userID, PriorityDay: day}))
}

func (s *GoalModel) MoveTask(ctx context.Context, userID, id uuid.UUID, day time.Time) error {
	return fault.Affected(s.store.MoveTask(ctx, db.MoveTaskParams{ID: id, UserID: userID, DueDay: day}))
}

func (s *GoalModel) MoveOverdue(ctx context.Context, u Owner) (int64, error) {
	return s.store.MoveOverdueTasks(ctx, db.MoveOverdueTasksParams{UserID: u.ID, Today: u.Today()})
}

func (s *GoalModel) StarTask(ctx context.Context, userID, id uuid.UUID) error {
	return fault.Affected(s.store.StarTask(ctx, db.StarTaskParams{ID: id, UserID: userID}))
}

func (s *GoalModel) DeleteTask(ctx context.Context, userID, id uuid.UUID) error {
	return fault.Affected(s.store.DeleteTask(ctx, db.DeleteTaskParams{ID: id, UserID: userID}))
}

func (s *GoalModel) OpenTasks(ctx context.Context, userID uuid.UUID, goalID, categoryID *uuid.UUID) ([]Task, error) {
	rows, err := s.store.ListOpenTasks(ctx, db.ListOpenTasksParams{UserID: userID, GoalID: goalID, CategoryID: categoryID})
	out := make([]Task, len(rows))
	for i, r := range rows {
		out[i] = Task(r)
	}
	return out, err
}

type DoneFilter struct {
	GoalID, CategoryID *uuid.UUID
	Since              *time.Time
	Search             *string
	Page               int
}

func (s *GoalModel) DoneTasks(ctx context.Context, userID uuid.UUID, f DoneFilter) (tasks []Task, more bool, err error) {
	rows, err := s.store.ListDoneTasks(ctx, db.ListDoneTasksParams{UserID: userID, GoalID: f.GoalID, CategoryID: f.CategoryID, Since: f.Since, Q: f.Search,
		PageSize: donePageSize + 1, PageStart: int32(f.Page) * donePageSize})
	for _, r := range rows {
		tasks = append(tasks, Task(r))
	}
	if len(tasks) > donePageSize {
		return tasks[:donePageSize], true, err
	}
	return tasks, false, err
}

func (s *GoalModel) TodayTasks(ctx context.Context, u Owner) ([]Task, error) {
	today := u.Today()
	start, _ := u.Bounds(today)
	rows, err := s.store.ListTodayTasks(ctx, db.ListTodayTasksParams{UserID: u.ID, Today: today, DayStart: start})
	out := make([]Task, len(rows))
	for i, r := range rows {
		out[i] = Task(r)
	}
	return out, err
}

type TaskPlan struct{ Overdue, Today, Upcoming, Anytime []Task }

func PlanTasks(open []Task, today time.Time) (p TaskPlan) {
	for _, t := range open {
		chosen := t.PriorityDay != nil && !t.PriorityDay.After(today)
		switch {
		case t.DueDay != nil && t.DueDay.Before(today):
			p.Overdue = append(p.Overdue, t)
		case chosen || (t.DueDay != nil && t.DueDay.Equal(today)):
			p.Today = append(p.Today, t)
		case t.DueDay != nil:
			p.Upcoming = append(p.Upcoming, t)
		default:
			p.Anytime = append(p.Anytime, t)
		}
	}
	slices.SortStableFunc(p.Today, func(a, b Task) int { return minuteOf(a, today) - minuteOf(b, today) })
	return p
}

func minuteOf(t Task, today time.Time) int {
	switch {
	case t.AtMinute != nil && t.DueDay != nil && t.DueDay.Equal(today):
		return int(*t.AtMinute)
	case t.Starred:
		return 1440
	}
	return 1441
}

func (s *GoalModel) TaskCategories(ctx context.Context, userID uuid.UUID) ([]db.ListTaskCategoriesRow, error) {
	return s.store.ListTaskCategories(ctx, userID)
}

func (s *GoalModel) AddTaskCategory(ctx context.Context, userID uuid.UUID, name string) error {
	name = strings.TrimSpace(name)
	v := fault.Invalid{}
	checkCategory(v, name)
	if err := v.Err(); err != nil {
		return err
	}
	_, err := s.store.AddTaskCategory(ctx, db.AddTaskCategoryParams{UserID: userID, Name: name})
	return err
}

func (s *GoalModel) UpdateTaskCategory(ctx context.Context, userID, id uuid.UUID, name string, colour int) error {
	name = strings.TrimSpace(name)
	v := fault.Invalid{}
	checkCategory(v, name)
	v.Add(colour < 0 || colour > 5, "colour", "Choose one of the colours.")
	if err := v.Err(); err != nil {
		return err
	}
	err := fault.Affected(s.store.UpdateTaskCategory(ctx, db.UpdateTaskCategoryParams{ID: id, UserID: userID, Name: name, Colour: int16(colour)}))
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return fault.Invalid{"name": "You already have a category called " + name + "."}
	}
	return err
}

func (s *GoalModel) DeleteTaskCategory(ctx context.Context, userID, id uuid.UUID) error {
	return fault.Affected(s.store.DeleteTaskCategory(ctx, db.DeleteTaskCategoryParams{ID: id, UserID: userID}))
}
