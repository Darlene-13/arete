package handlers

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Darlene-13/arete/internal/civil"
	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/middleware"
	"github.com/Darlene-13/arete/internal/models"
	"github.com/Darlene-13/arete/internal/templates"
)

func workDay(c *gin.Context) time.Time {
	today := middleware.Owner(c).Today()
	day, err := civil.Parse(c.Query("day"))
	if err != nil || day.Year() < 1000 || day.After(today) {
		return today
	}
	return day
}

func workInput(f *form) models.WorkInput {
	return models.WorkInput{Day: f.mustDay("day"), What: f.text("what"), Why: f.text("why"), Project: f.text("project"), Pending: f.text("pending")}
}

func (h *Handlers) workPage(c *gin.Context, status int, d templates.WorkPage) error {
	ctx, u := c.Request.Context(), middleware.Owner(c)
	d.Today = u.Today()
	err := all(
		func() error {
			days, err := h.work.Days(ctx, u.ID, d.Day, 1)
			d.Log = days[0]
			return err
		},
		func() (err error) { d.Pending, err = h.work.Pending(ctx, u.ID); return err },
		func() (err error) { d.Projects, err = h.work.Projects(ctx, u.ID); return err },
	)
	if err != nil {
		return err
	}
	return h.showStatus(c, status, "Work log", "work", templates.Work(d))
}

func (h *Handlers) WorkHandler(c *gin.Context) error {
	day := workDay(c)
	return h.workPage(c, http.StatusOK, templates.WorkPage{Day: day, In: models.WorkInput{Day: day}})
}

func (h *Handlers) WorkAddHandler(c *gin.Context) error {
	f, u := newForm(c), middleware.Owner(c)
	in := workInput(f)
	in.Done = strings.TrimSpace(in.Pending) == ""
	err := f.bad.Err()
	if err == nil {
		err = h.work.Add(c.Request.Context(), u, in)
	}
	var invalid fault.Invalid
	if errors.As(err, &invalid) {
		day := in.Day
		if day.IsZero() || day.After(u.Today()) {
			day = u.Today()
		}
		return h.workPage(c, http.StatusUnprocessableEntity, templates.WorkPage{Day: day, In: in, Alert: invalid.Error(), Errors: invalid})
	}
	if err != nil {
		return err
	}
	return h.goTo(c, templates.WorkHref(in.Day), "Added to your work log.")
}

func (h *Handlers) WorkWeekHandler(c *gin.Context) error {
	ctx, u := c.Request.Context(), middleware.Owner(c)
	d := templates.WorkWeekPage{Today: u.Today(), Start: models.WeekStart(workDay(c))}
	err := all(
		func() (err error) { d.Days, err = h.work.Days(ctx, u.ID, d.Start, 7); return err },
		func() (err error) { d.Pending, err = h.work.Pending(ctx, u.ID); return err },
	)
	if err != nil {
		return err
	}
	return h.show(c, "Work week", "work", templates.WorkWeek(d))
}

func (h *Handlers) WorkSearchHandler(c *gin.Context) error {
	d := templates.WorkSearchPage{Query: strings.TrimSpace(c.Query("q")), Page: pageNumber(c), Today: middleware.Owner(c).Today()}
	if d.Query != "" {
		var err error
		if d.Items, d.More, err = h.work.Search(c.Request.Context(), middleware.Owner(c).ID, d.Query, d.Page); err != nil {
			return err
		}
	}
	return h.show(c, "Search work log", "work", templates.WorkSearch(d))
}

func (h *Handlers) WorkEditHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	w, err := h.work.Get(c.Request.Context(), middleware.Owner(c).ID, id)
	if err != nil {
		return err
	}
	return h.workEditor(c, http.StatusOK, templates.WorkForm{ID: id, In: models.WorkInput{Day: w.Day, What: w.What, Why: w.Why, Project: w.Project,
		Pending: w.Pending, Done: w.DoneDay != nil}})
}

func (h *Handlers) workEditor(c *gin.Context, status int, d templates.WorkForm) (err error) {
	u := middleware.Owner(c)
	d.Today = u.Today()
	if d.Projects, err = h.work.Projects(c.Request.Context(), u.ID); err != nil {
		return err
	}
	return h.showStatus(c, status, "Edit work", "work", templates.WorkEditor(d))
}

func (h *Handlers) WorkUpdateHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	f := newForm(c)
	in := workInput(f)
	in.Done = f.text("done") == "1"
	if err = f.bad.Err(); err == nil {
		err = h.work.Update(c.Request.Context(), middleware.Owner(c), id, in)
	}
	var invalid fault.Invalid
	if errors.As(err, &invalid) {
		return h.workEditor(c, http.StatusUnprocessableEntity, templates.WorkForm{ID: id, In: in, Alert: invalid.Error(), Errors: invalid})
	}
	if err != nil {
		return err
	}
	return h.goTo(c, templates.WorkHref(in.Day), "Saved.")
}

func (h *Handlers) WorkDoneHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	ctx, u, notice := c.Request.Context(), middleware.Owner(c), "Finished."
	if c.PostForm("done") == "1" {
		err = h.work.Finish(ctx, u, id)
	} else {
		notice, err = "Back on your pending list.", h.work.Reopen(ctx, u.ID, id)
	}
	if err != nil {
		return err
	}
	return h.goTo(c, back(c, "/work"), notice)
}

func (h *Handlers) WorkDeleteHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	ctx, u := c.Request.Context(), middleware.Owner(c)
	w, err := h.work.Get(ctx, u.ID, id)
	if err != nil {
		return err
	}
	if err := h.work.Delete(ctx, u.ID, id); err != nil {
		return err
	}
	return h.goTo(c, templates.WorkHref(w.Day), "Deleted.")
}
