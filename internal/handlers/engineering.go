package handlers

import (
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"

	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/middleware"
	"github.com/Darlene-13/arete/internal/models"
	"github.com/Darlene-13/arete/internal/templates"
)

func (h *Handlers) EngineeringHandler(c *gin.Context) error {
	c.Redirect(http.StatusSeeOther, "/engineering/"+models.EngineeringAreas[0])
	return nil
}

func (h *Handlers) EngineeringAreaHandler(c *gin.Context) error {
	area := c.Param("area")
	if !slices.Contains(models.EngineeringAreas, area) {
		return fault.ErrNotFound
	}
	ctx, u := c.Request.Context(), middleware.Owner(c)
	d := templates.EngineeringData{Area: area, Today: u.Today()}
	err := all(
		func() (err error) { d.Paths, err = h.learning.AreaPaths(ctx, u.ID, area); return err },
		func() (err error) { d.Topics, err = h.learning.AreaTopics(ctx, u.ID, area); return err },
		func() (err error) { d.Evidence, err = h.learning.AreaEvidence(ctx, u.ID, area); return err },
		func() (err error) { d.Study, err = h.learning.AreaStudy(ctx, u.ID, area); return err },
	)
	if err != nil {
		return err
	}
	return h.show(c, templates.AreaName(area), "engineering", templates.Engineering(d))
}
