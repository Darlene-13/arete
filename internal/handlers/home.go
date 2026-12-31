package handlers

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Darlene-13/arete/internal/civil"
	"github.com/Darlene-13/arete/internal/middleware"
	"github.com/Darlene-13/arete/internal/models"
	"github.com/Darlene-13/arete/internal/postgres/db"
	"github.com/Darlene-13/arete/internal/templates"
)

func (h *Handlers) LandingHandler(c *gin.Context) error {
	u := middleware.Owner(c)
	today := u.Today()
	ctx := c.Request.Context()
	pictures, err := h.vision.Pictures(ctx, u.ID)
	if err != nil {
		return err
	}
	look, err := h.vision.Board(ctx, u.ID)
	if err != nil {
		return err
	}
	if look.Ready && len(pictures) > 0 {
		h.page(c, http.StatusOK, templates.LandingBoard(today, pictures, look.Italic))
		return nil
	}
	activity, err := h.chronicle.Activity(ctx, u.ID, civil.Date(today.Year(), 1, 1), civil.Date(today.Year()+1, 1, 1))
	if err != nil {
		return err
	}
	h.page(c, http.StatusOK, templates.Landing(today, activity))
	return nil
}

func (h *Handlers) HomeHandler(c *gin.Context) error {
	ctx, u := c.Request.Context(), middleware.Owner(c)
	today := u.Today()
	d := templates.HomeData{Page: templates.Page{User: u}, Today: today}
	active, reading := "active", "reading"
	tomorrow := today.AddDate(0, 0, 1)
	err := all(
		func() (err error) {
			d.Year, err = h.chronicle.Activity(ctx, u.ID, civil.Date(today.Year(), 1, 1), civil.Date(today.Year()+1, 1, 1))
			return err
		},
		func() (err error) { d.Tasks, err = h.goals.TodayTasks(ctx, u); return err },
		func() error {
			habits, err := h.goals.Habits(ctx, u.ID, today, today)
			for _, h := range habits {
				if h.ArchivedAt == nil {
					d.Habits = append(d.Habits, h)
				}
			}
			return err
		},
		func() (err error) {
			d.Events, err = h.chronicle.Events(ctx, u.ID, today, today.AddDate(0, 0, 15))
			return err
		},
		func() (err error) { d.Deadlines, err = h.goals.Deadlines(ctx, u, 14); return err },
		func() (err error) { d.Stoic, err = h.journal.StoicOn(ctx, u.ID, today); return err },
		func() (err error) { d.Focused, err = h.focus.Today(ctx, u); return err },
		func() (err error) { d.VisionDue, err = h.vision.FollowUpDue(ctx, u); return err },
		func() (err error) { d.WorkPending, err = h.work.PendingCount(ctx, u.ID); return err },
		func() (err error) { d.Drafts, err = h.journal.Drafts(ctx, u.ID); return err },
		func() (err error) { d.Goals, err = h.goals.List(ctx, u.ID, &active); return err },
		func() (err error) { d.Reading, err = h.library.List(ctx, u.ID, &reading, nil); return err },
		func() (err error) { d.Paths, err = h.learning.Paths(ctx, u.ID, &active); return err },
		func() (err error) { d.Reviews, err = h.learning.DueForReview(ctx, u); return err },
		func() (err error) {
			d.Written, _, err = h.journal.List(ctx, u.ID, models.JournalFilter{From: &today, To: &tomorrow, HideDrafts: true})
			return err
		},
		func() (err error) {
			d.Recent, _, err = h.journal.List(ctx, u.ID, models.JournalFilter{To: &tomorrow, HideDrafts: true})
			d.Recent = d.Recent[:min(3, len(d.Recent))]
			return err
		},
	)
	if err != nil {
		return err
	}
	return h.show(c, "Command Centre", "home", templates.Home(d))
}

func (h *Handlers) activeGoals(ctx context.Context, c *gin.Context) ([]db.ListGoalsRow, error) {
	active := "active"
	return h.goals.List(ctx, middleware.Owner(c).ID, &active)
}
