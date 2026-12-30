package handlers

import (
	"strconv"
	"uuid"

	"github.com/gin-gonic/gin"

	"github.com/Darlene-13/arete/internal/civil"
	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/middleware"
	"github.com/Darlene-13/arete/internal/models"
	"github.com/Darlene-13/arete/internal/templates"
)

func (h *Handlers) StoicHandler(c *gin.Context) error {
	u := middleware.Owner(c)
	d := templates.StoicData{Today: u.Today(), Year: u.Today().Year()}
	if y, err := strconv.Atoi(c.Query("year")); err == nil && y >= 1000 && y <= 9998 {
		d.Year = y
	}
	var err error
	if d.Entries, err = h.journal.Stoic(c.Request.Context(), u.ID, d.Year, d.Today); err != nil {
		return err
	}
	return h.show(c, "Daily Stoic", "stoic", templates.Stoic(d))
}

func (h *Handlers) StoicDayHandler(c *gin.Context) error {
	day, err := civil.Parse(c.Param("day"))
	if err != nil {
		return fault.ErrNotFound
	}
	e, err := h.journal.StoicOn(c.Request.Context(), middleware.Owner(c).ID, day)
	if err != nil {
		return err
	}
	if e != nil {
		return h.goTo(c, templates.EntryHref(*e), "")
	}
	return h.show(c, "Daily Stoic", "stoic", templates.JournalEditor(templates.JournalForm{ID: uuid.NewV7().String(), Type: models.JournalStoic, Day: day, Draft: true}))
}
