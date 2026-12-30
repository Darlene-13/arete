package handlers

import (
	"github.com/gin-gonic/gin"

	"github.com/Darlene-13/arete/internal/civil"
	"github.com/Darlene-13/arete/internal/middleware"
	"github.com/Darlene-13/arete/internal/templates"
)

func (h *Handlers) SettingsHandler(c *gin.Context) error {
	return h.show(c, "Settings", "settings", templates.Settings(templates.Page{User: middleware.Owner(c)}))
}

func (h *Handlers) SettingsProfileHandler(c *gin.Context) error {
	f := newForm(c)
	hour := f.integer("day_starts_at")
	if err := f.bad.Err(); err != nil {
		return err
	}
	if err := h.Owner.UpdateProfile(c.Request.Context(), middleware.Owner(c), f.text("name"), c.PostForm("timezone"), hour); err != nil {
		return err
	}
	return h.goTo(c, "/settings", "Saved.")
}

func (h *Handlers) SettingsExportHandler(c *gin.Context) error {
	attachment(c, "application/zip", "arete-"+middleware.Owner(c).Today().Format(civil.Layout)+".zip")
	return h.streamed(c, h.export.Archive(c.Request.Context(), c.Writer, middleware.Owner(c).ID))
}
