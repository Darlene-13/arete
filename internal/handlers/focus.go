package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/middleware"
	"github.com/Darlene-13/arete/internal/models"
	"github.com/Darlene-13/arete/internal/templates"
)

func (h *Handlers) focusData(c *gin.Context) (templates.FocusData, error) {
	ctx, u := c.Request.Context(), middleware.Owner(c)
	d := templates.FocusData{User: u, Today: u.Today()}
	start, _ := u.Bounds(d.Today)
	err := all(
		func() (err error) { d.Seconds, err = h.focus.Today(ctx, u); return err },
		func() error {
			open, err := h.goals.OpenTasks(ctx, u.ID, nil, nil)
			d.Plan = models.PlanTasks(open, d.Today)
			return err
		},
		func() (err error) {
			d.Done, _, err = h.goals.DoneTasks(ctx, u.ID, models.DoneFilter{Since: &start})
			return err
		},
	)
	return d, err
}

func (h *Handlers) FocusTasksHandler(c *gin.Context) error {
	d, err := h.focusData(c)
	if err != nil {
		return err
	}
	h.page(c, http.StatusOK, templates.FocusTasks(d))
	return nil
}

func (h *Handlers) FocusHandler(c *gin.Context) error {
	d, err := h.focusData(c)
	if err != nil {
		return err
	}
	h.page(c, http.StatusOK, templates.Focus(d))
	return nil
}

func (h *Handlers) FocusSaveHandler(c *gin.Context) error {
	f, u := newForm(c), middleware.Owner(c)
	id := f.id("id")
	started, err := time.Parse(time.RFC3339, f.text("started"))
	f.bad.Add(id == nil, "id", "This session is missing its number.")
	f.bad.Add(err != nil, "started", "This session is missing its start time.")
	in := models.FocusInput{TaskID: f.id("task_id"), Label: f.text("label"), Started: started, Seconds: f.integer("seconds")}
	if err := f.bad.Err(); err != nil {
		return err
	}
	in.ID = *id
	if err := h.focus.Save(c.Request.Context(), u, in); err != nil {
		return err
	}
	today, err := h.focus.Today(c.Request.Context(), u)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, gin.H{"today": today})
	return nil
}

func (h *Handlers) FocusRecordHandler(c *gin.Context) error {
	r, err := h.focus.Record(c.Request.Context(), middleware.Owner(c))
	if err != nil {
		return err
	}
	return h.show(c, "Focus record", "focus", templates.FocusRecord(r, middleware.Owner(c)))
}

func (h *Handlers) FocusDeleteHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return fault.ErrNotFound
	}
	if err := h.focus.Delete(c.Request.Context(), middleware.Owner(c).ID, id); err != nil {
		return err
	}
	return h.goTo(c, "/focus/record", "Session deleted.")
}
