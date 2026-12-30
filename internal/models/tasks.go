package models

import (
	"context"
	"errors"
	"strings"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/postgres/db"
)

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

func (s *GoalModel) AddTask(ctx context.Context, userID uuid.UUID, in TaskInput) error {
	if err := in.check(); err != nil {
		return err
	}
	return fault.Affected(s.store.InsertTask(ctx, db.InsertTaskParams{UserID: userID, Title: in.Title, DueDay: in.Due, GoalID: in.GoalID, PriorityDay: in.Priority}))
}

func (s *GoalModel) UpdateTask(ctx context.Context, userID, id uuid.UUID, in TaskInput) error {
	if err := in.check(); err != nil {
		return err
	}
	return fault.Affected(s.store.UpdateTask(ctx, db.UpdateTaskParams{ID: id, UserID: userID, Title: in.Title, DueDay: in.Due, GoalID: in.GoalID}))
}

func (s *GoalModel) Task(ctx context.Context, userID, id uuid.UUID) (db.Task, error) {
	t, err := s.store.GetTask(ctx, db.GetTaskParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return t, fault.ErrNotFound
	}
	return t, err
}

func (s *GoalModel) DeleteTask(ctx context.Context, userID, id uuid.UUID) error {
	return fault.Affected(s.store.DeleteTask(ctx, db.DeleteTaskParams{ID: id, UserID: userID}))
}

func (s *GoalModel) OpenTasks(ctx context.Context, userID uuid.UUID, goalID *uuid.UUID) ([]db.ListOpenTasksRow, error) {
	return s.store.ListOpenTasks(ctx, db.ListOpenTasksParams{UserID: userID, GoalID: goalID})
}

func (s *GoalModel) DoneTasks(ctx context.Context, userID uuid.UUID, goalID *uuid.UUID) ([]db.ListDoneTasksRow, error) {
	return s.store.ListDoneTasks(ctx, db.ListDoneTasksParams{UserID: userID, GoalID: goalID})
}

func (s *GoalModel) TodayTasks(ctx context.Context, u Owner) ([]db.ListTodayTasksRow, error) {
	today := u.Today()
	start, _ := u.Bounds(today)
	return s.store.ListTodayTasks(ctx, db.ListTodayTasksParams{UserID: u.ID, Today: today, DayStart: start})
}
