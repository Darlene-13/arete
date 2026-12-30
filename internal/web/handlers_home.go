package web

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Darlene-13/arete/internal/civil"
	"github.com/Darlene-13/arete/internal/database/db"
	"github.com/Darlene-13/arete/internal/goals"
	"github.com/Darlene-13/arete/internal/journal"
	"github.com/Darlene-13/arete/internal/web/views"
)

func all(fns ...func() error) error {
	errs := make([]error, len(fns))
	var wg sync.WaitGroup
	for i, fn := range fns {
		wg.Go(func() { errs[i] = fn() })
	}
	wg.Wait()
	return errors.Join(errs...)
}

func (a *App) home(c *gin.Context) error {
	ctx, u := c.Request.Context(), user(c)
	today := u.Today()
	d := views.HomeData{Page: views.Page{User: u}, Today: today}
	active, reading := "active", "reading"
	tomorrow := today.AddDate(0, 0, 1)
	err := all(
		func() (err error) {
			d.Year, err = a.chronicle.Activity(ctx, u.ID, civil.Date(today.Year(), 1, 1), civil.Date(today.Year()+1, 1, 1))
			return err
		},
		func() error {
			rows, err := a.goals.TodayTasks(ctx, u)
			for _, r := range rows {
				d.Tasks = append(d.Tasks, views.Task(r))
			}
			return err
		},
		func() error {
			habits, err := a.goals.Habits(ctx, u.ID, today, today)
			for _, h := range habits {
				if h.ArchivedAt == nil {
					d.Habits = append(d.Habits, h)
				}
			}
			return err
		},
		func() (err error) {
			d.Events, err = a.chronicle.Events(ctx, u.ID, today, today.AddDate(0, 0, 15))
			return err
		},
		func() (err error) { d.Deadlines, err = a.goals.Deadlines(ctx, u, 14); return err },
		func() (err error) { d.Goals, err = a.goals.List(ctx, u.ID, &active); return err },
		func() (err error) { d.Reading, err = a.library.List(ctx, u.ID, &reading, nil); return err },
		func() (err error) { d.Paths, err = a.learning.Paths(ctx, u.ID, &active); return err },
		func() (err error) { d.Reviews, err = a.learning.DueForReview(ctx, u); return err },
		func() (err error) {
			d.Written, _, err = a.journal.List(ctx, u.ID, journal.Filter{From: &today, To: &tomorrow})
			return err
		},
		func() (err error) {
			d.Recent, _, err = a.journal.List(ctx, u.ID, journal.Filter{To: &tomorrow})
			d.Recent = d.Recent[:min(3, len(d.Recent))]
			return err
		},
	)
	if err != nil {
		return err
	}
	return a.show(c, "Command Centre", "home", views.Home(d))
}

func (a *App) activeGoals(ctx context.Context, c *gin.Context) ([]db.ListGoalsRow, error) {
	active := "active"
	return a.goals.List(ctx, user(c).ID, &active)
}

func (a *App) habitWindow(c *gin.Context) (days []time.Time, list []goals.Habit, err error) {
	today := user(c).Today()
	for i := 13; i >= 0; i-- {
		days = append(days, today.AddDate(0, 0, -i))
	}
	list, err = a.goals.Habits(c.Request.Context(), user(c).ID, days[0], today)
	return days, list, err
}
