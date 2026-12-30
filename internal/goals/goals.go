package goals

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/Darlene-13/arete/internal/database"
	"github.com/Darlene-13/arete/internal/database/db"
	"github.com/Darlene-13/arete/internal/entity"
	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/owner"
)

var Statuses = []string{"active", "paused", "achieved", "released"}

type Goal = db.GetGoalRow

type Input struct {
	ID          uuid.UUID
	Title       string
	Description string
	Status      string
	Target      *time.Time
	Tags        []string
	Version     int32
}

type Service struct{ store *database.Store }

func New(store *database.Store) *Service { return &Service{store} }

func (in *Input) prepare() (entity.Draft, error) {
	in.Title = strings.TrimSpace(in.Title)
	d := entity.Draft{ID: in.ID, Kind: entity.Goal, Title: in.Title, Body: in.Description, Tags: in.Tags}
	v := fault.Invalid{}
	d.Check(v, true)
	v.Add(!slices.Contains(Statuses, in.Status), "status", "Choose a status.")
	return d, v.Err()
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, in Input) (uuid.UUID, error) {
	in.ID, in.Status = uuid.NewV7(), "active"
	d, err := in.prepare()
	if err != nil {
		return in.ID, err
	}
	return in.ID, s.store.InTx(ctx, func(q *db.Queries) error {
		if err := entity.Create(ctx, q, userID, d); err != nil {
			return err
		}
		return q.InsertGoal(ctx, db.InsertGoalParams{ID: in.ID, Description: in.Description, TargetDay: in.Target})
	})
}

func (s *Service) Update(ctx context.Context, userID uuid.UUID, in Input) error {
	d, err := in.prepare()
	if err != nil {
		return err
	}
	return s.store.InTx(ctx, func(q *db.Queries) error {
		if _, err := entity.Update(ctx, q, userID, d, in.Version); err != nil {
			return err
		}
		return q.UpdateGoal(ctx, db.UpdateGoalParams{ID: in.ID, Description: in.Description, TargetDay: in.Target, Status: in.Status})
	})
}

func (s *Service) Get(ctx context.Context, userID, id uuid.UUID) (Goal, error) {
	g, err := s.store.GetGoal(ctx, db.GetGoalParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return g, fault.NotFound
	}
	return g, err
}

func (s *Service) List(ctx context.Context, userID uuid.UUID, status *string) ([]db.ListGoalsRow, error) {
	return s.store.ListGoals(ctx, db.ListGoalsParams{UserID: userID, Status: status})
}

func (s *Service) Milestones(ctx context.Context, userID, goalID uuid.UUID) ([]db.Milestone, error) {
	return s.store.ListMilestones(ctx, db.ListMilestonesParams{GoalID: goalID, UserID: userID})
}

func shortText(v fault.Invalid, field, value, missing string) {
	v.Add(value == "", field, missing)
	v.Add(utf8.RuneCountInString(value) > entity.MaxTitle, field, "Keep this under 300 characters.")
}

func (s *Service) AddMilestone(ctx context.Context, userID, goalID uuid.UUID, title string, due *time.Time) error {
	title = strings.TrimSpace(title)
	v := fault.Invalid{}
	shortText(v, "title", title, "Describe the milestone.")
	if err := v.Err(); err != nil {
		return err
	}
	return fault.Affected(s.store.AddMilestone(ctx, db.AddMilestoneParams{UserID: userID, GoalID: goalID, Title: title, DueDay: due}))
}

func ownerOf(id uuid.UUID, err error) (uuid.UUID, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return id, fault.NotFound
	}
	return id, err
}

func (s *Service) ToggleMilestone(ctx context.Context, userID, id uuid.UUID) (goalID uuid.UUID, err error) {
	return ownerOf(s.store.ToggleMilestone(ctx, db.ToggleMilestoneParams{ID: id, UserID: userID}))
}

func (s *Service) DeleteMilestone(ctx context.Context, userID, id uuid.UUID) (goalID uuid.UUID, err error) {
	return ownerOf(s.store.DeleteMilestone(ctx, db.DeleteMilestoneParams{ID: id, UserID: userID}))
}

type TaskInput struct {
	Title    string
	Due      *time.Time
	GoalID   *uuid.UUID
	Priority *time.Time
}

func (in *TaskInput) check() error {
	in.Title = strings.TrimSpace(in.Title)
	v := fault.Invalid{}
	shortText(v, "title", in.Title, "Describe the task.")
	return v.Err()
}

func (s *Service) AddTask(ctx context.Context, userID uuid.UUID, in TaskInput) error {
	if err := in.check(); err != nil {
		return err
	}
	return fault.Affected(s.store.InsertTask(ctx, db.InsertTaskParams{UserID: userID, Title: in.Title, DueDay: in.Due, GoalID: in.GoalID, PriorityDay: in.Priority}))
}

func (s *Service) UpdateTask(ctx context.Context, userID, id uuid.UUID, in TaskInput) error {
	if err := in.check(); err != nil {
		return err
	}
	return fault.Affected(s.store.UpdateTask(ctx, db.UpdateTaskParams{ID: id, UserID: userID, Title: in.Title, DueDay: in.Due, GoalID: in.GoalID}))
}

func (s *Service) Task(ctx context.Context, userID, id uuid.UUID) (db.Task, error) {
	t, err := s.store.GetTask(ctx, db.GetTaskParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return t, fault.NotFound
	}
	return t, err
}

func (s *Service) SetTaskDone(ctx context.Context, userID, id uuid.UUID, done bool) error {
	return fault.Affected(s.store.SetTaskDone(ctx, db.SetTaskDoneParams{ID: id, UserID: userID, Done: done}))
}

func (s *Service) SetTaskPriority(ctx context.Context, userID, id uuid.UUID, day *time.Time) error {
	return fault.Affected(s.store.SetTaskPriority(ctx, db.SetTaskPriorityParams{ID: id, UserID: userID, PriorityDay: day}))
}

func (s *Service) DeleteTask(ctx context.Context, userID, id uuid.UUID) error {
	return fault.Affected(s.store.DeleteTask(ctx, db.DeleteTaskParams{ID: id, UserID: userID}))
}

func (s *Service) OpenTasks(ctx context.Context, userID uuid.UUID, goalID *uuid.UUID) ([]db.ListOpenTasksRow, error) {
	return s.store.ListOpenTasks(ctx, db.ListOpenTasksParams{UserID: userID, GoalID: goalID})
}

func (s *Service) DoneTasks(ctx context.Context, userID uuid.UUID, goalID *uuid.UUID) ([]db.ListDoneTasksRow, error) {
	return s.store.ListDoneTasks(ctx, db.ListDoneTasksParams{UserID: userID, GoalID: goalID})
}

func (s *Service) TodayTasks(ctx context.Context, u owner.User) ([]db.ListTodayTasksRow, error) {
	today := u.Today()
	start, _ := u.Bounds(today)
	return s.store.ListTodayTasks(ctx, db.ListTodayTasksParams{UserID: u.ID, Today: today, DayStart: start})
}

func (s *Service) Deadlines(ctx context.Context, u owner.User, days int) ([]db.ListDeadlinesRow, error) {
	today := u.Today()
	return s.store.ListDeadlines(ctx, db.ListDeadlinesParams{UserID: u.ID, FromDay: today, ToDay: today.AddDate(0, 0, days)})
}

type Habit struct {
	db.ListHabitsRow
	Marked map[time.Time]bool
}

func (s *Service) Habits(ctx context.Context, userID uuid.UUID, from, to time.Time) ([]Habit, error) {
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

func (s *Service) AddHabit(ctx context.Context, u owner.User, name string, goalID *uuid.UUID) error {
	name = strings.TrimSpace(name)
	v := fault.Invalid{}
	shortText(v, "name", name, "Name the habit.")
	if err := v.Err(); err != nil {
		return err
	}
	return fault.Affected(s.store.InsertHabit(ctx, db.InsertHabitParams{UserID: u.ID, Name: name, StartedDay: u.Today(), GoalID: goalID}))
}

func (s *Service) RenameHabit(ctx context.Context, userID, id uuid.UUID, name string) error {
	name = strings.TrimSpace(name)
	v := fault.Invalid{}
	shortText(v, "name", name, "Name the habit.")
	if err := v.Err(); err != nil {
		return err
	}
	return fault.Affected(s.store.RenameHabit(ctx, db.RenameHabitParams{ID: id, UserID: userID, Name: name}))
}

func (s *Service) MarkHabit(ctx context.Context, u owner.User, id uuid.UUID, day time.Time, done bool) error {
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

func (s *Service) ArchiveHabit(ctx context.Context, userID, id uuid.UUID, archived bool) error {
	return fault.Affected(s.store.SetHabitArchived(ctx, db.SetHabitArchivedParams{ID: id, UserID: userID, Archived: archived}))
}

func (s *Service) DeleteHabit(ctx context.Context, userID, id uuid.UUID) error {
	return fault.Affected(s.store.DeleteHabit(ctx, db.DeleteHabitParams{ID: id, UserID: userID}))
}
