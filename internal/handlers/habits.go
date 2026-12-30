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

func (h *Handlers) HabitListHandler(c *gin.Context) error {
	days, list, err := h.habitWindow(c)
	if err != nil {
		return err
	}
	active, err := h.activeGoals(c.Request.Context(), c)
	if err != nil {
		return err
	}
	return h.show(c, "Habits", "goals", templates.HabitList(days, list, active))
}

func (h *Handlers) HabitAddHandler(c *gin.Context) error {
	f := newForm(c)
	goalID := f.id("goal_id")
	if err := f.bad.Err(); err != nil {
		return err
	}
	if err := h.goals.AddHabit(c.Request.Context(), middleware.Owner(c), f.text("name"), goalID); err != nil {
		return err
	}
	return h.goTo(c, "/habits", "")
}

func (h *Handlers) HabitRenameHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	if err := h.goals.RenameHabit(c.Request.Context(), middleware.Owner(c).ID, id, c.PostForm("name")); err != nil {
		return err
	}
	return h.goTo(c, "/habits", "")
}

func (h *Handlers) HabitMarkHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	f := newForm(c)
	day := f.mustDay("day")
	if err := f.bad.Err(); err != nil {
		return err
	}
	if day.IsZero() {
		return fault.Invalid{"day": "Choose a date."}
	}
	if err := h.goals.MarkHabit(c.Request.Context(), middleware.Owner(c), id, day, c.PostForm("done") == "1"); err != nil {
		return err
	}
	return h.done(c, "/habits")
}

func (h *Handlers) HabitArchiveHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	if err := h.goals.ArchiveHabit(c.Request.Context(), middleware.Owner(c).ID, id, c.PostForm("archived") == "1"); err != nil {
		return err
	}
	return h.goTo(c, "/habits", "")
}

func (h *Handlers) HabitDeleteHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	if err := h.goals.DeleteHabit(c.Request.Context(), middleware.Owner(c).ID, id); err != nil {
		return err
	}
	c.Redirect(http.StatusSeeOther, "/habits")
	return nil
}

func (h *Handlers) habitWindow(c *gin.Context) (days []time.Time, list []models.Habit, err error) {
	today := middleware.Owner(c).Today()
	for i := 13; i >= 0; i-- {
		days = append(days, today.AddDate(0, 0, -i))
	}
	list, err = h.goals.Habits(c.Request.Context(), middleware.Owner(c).ID, days[0], today)
	return days, list, err
}
