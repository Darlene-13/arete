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

	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/postgres"
	"github.com/Darlene-13/arete/internal/postgres/db"
)

var GoalStatuses = []string{"active", "paused", "achieved", "released"}

type Goal = db.GetGoalRow

type GoalInput struct {
	ID          uuid.UUID
	Title       string
	Description string
	Status      string
	Target      *time.Time
	Tags        []string
	Version     int32
}

type GoalModel struct{ store *postgres.Store }

func NewGoalModel(store *postgres.Store) *GoalModel { return &GoalModel{store} }

func (in *GoalInput) prepare() (EntityDraft, error) {
	in.Title = strings.TrimSpace(in.Title)
	d := EntityDraft{ID: in.ID, Kind: KindGoal, Title: in.Title, Body: in.Description, Tags: in.Tags}
	v := fault.Invalid{}
	d.Check(v, true)
	v.Add(!slices.Contains(GoalStatuses, in.Status), "status", "Choose a status.")
	return d, v.Err()
}

func (s *GoalModel) Create(ctx context.Context, userID uuid.UUID, in GoalInput) (uuid.UUID, error) {
	in.ID, in.Status = uuid.NewV7(), "active"
	d, err := in.prepare()
	if err != nil {
		return in.ID, err
	}
	return in.ID, s.store.InTx(ctx, func(q *db.Queries) error {
		if err := CreateEntity(ctx, q, userID, d); err != nil {
			return err
		}
		return q.InsertGoal(ctx, db.InsertGoalParams{ID: in.ID, Description: in.Description, TargetDay: in.Target})
	})
}

func (s *GoalModel) Update(ctx context.Context, userID uuid.UUID, in GoalInput) error {
	d, err := in.prepare()
	if err != nil {
		return err
	}
	return s.store.InTx(ctx, func(q *db.Queries) error {
		if _, err := UpdateEntity(ctx, q, userID, d, in.Version); err != nil {
			return err
		}
		return q.UpdateGoal(ctx, db.UpdateGoalParams{ID: in.ID, Description: in.Description, TargetDay: in.Target, Status: in.Status})
	})
}

func (s *GoalModel) Get(ctx context.Context, userID, id uuid.UUID) (Goal, error) {
	g, err := s.store.GetGoal(ctx, db.GetGoalParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return g, fault.ErrNotFound
	}
	return g, err
}

func (s *GoalModel) List(ctx context.Context, userID uuid.UUID, status *string) ([]db.ListGoalsRow, error) {
	return s.store.ListGoals(ctx, db.ListGoalsParams{UserID: userID, Status: status})
}

func (s *GoalModel) Milestones(ctx context.Context, userID, goalID uuid.UUID) ([]db.Milestone, error) {
	return s.store.ListMilestones(ctx, db.ListMilestonesParams{GoalID: goalID, UserID: userID})
}

func shortText(v fault.Invalid, field, value, missing string) {
	v.Add(value == "", field, missing)
	v.Add(utf8.RuneCountInString(value) > MaxTitle, field, "Keep this under 300 characters.")
}

func (s *GoalModel) AddMilestone(ctx context.Context, userID, goalID uuid.UUID, title string, due *time.Time) error {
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
		return id, fault.ErrNotFound
	}
	return id, err
}

func (s *GoalModel) ToggleMilestone(ctx context.Context, userID, id uuid.UUID) (goalID uuid.UUID, err error) {
	return ownerOf(s.store.ToggleMilestone(ctx, db.ToggleMilestoneParams{ID: id, UserID: userID}))
}

func (s *GoalModel) DeleteMilestone(ctx context.Context, userID, id uuid.UUID) (goalID uuid.UUID, err error) {
	return ownerOf(s.store.DeleteMilestone(ctx, db.DeleteMilestoneParams{ID: id, UserID: userID}))
}

func (s *GoalModel) SetTaskDone(ctx context.Context, userID, id uuid.UUID, done bool) error {
	return fault.Affected(s.store.SetTaskDone(ctx, db.SetTaskDoneParams{ID: id, UserID: userID, Done: done}))
}

func (s *GoalModel) SetTaskPriority(ctx context.Context, userID, id uuid.UUID, day *time.Time) error {
	return fault.Affected(s.store.SetTaskPriority(ctx, db.SetTaskPriorityParams{ID: id, UserID: userID, PriorityDay: day}))
}

func (s *GoalModel) Deadlines(ctx context.Context, u Owner, days int) ([]db.ListDeadlinesRow, error) {
	today := u.Today()
	return s.store.ListDeadlines(ctx, db.ListDeadlinesParams{UserID: u.ID, FromDay: today, ToDay: today.AddDate(0, 0, days)})
}
