package web

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Darlene-13/arete/internal/civil"
	"github.com/Darlene-13/arete/internal/web/views"
)

func (a *App) settings(c *gin.Context) error {
	return a.show(c, "Settings", "settings", views.Settings(views.Page{User: user(c)}))
}

func (a *App) settingsProfile(c *gin.Context) error {
	f := newForm(c)
	hour := f.integer("day_starts_at")
	if err := f.bad.Err(); err != nil {
		return err
	}
	if err := a.owner.UpdateProfile(c.Request.Context(), user(c), f.text("name"), c.PostForm("timezone"), hour); err != nil {
		return err
	}
	return a.goTo(c, "/settings", "Saved.")
}

func (a *App) settingsExport(c *gin.Context) error {
	attachment(c, "application/zip", "arete-"+user(c).Today().Format(civil.Layout)+".zip")
	return a.streamed(c, a.export.Archive(c.Request.Context(), c.Writer, user(c).ID))
}

func attachment(c *gin.Context, contentType, name string) {
	c.Header("Content-Type", contentType)
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename*=UTF-8''%s", pathEscape(name)))
}

func (a *App) streamed(c *gin.Context, err error) error {
	if err == nil {
		return nil
	}
	if !c.Writer.Written() {
		c.Writer.Header().Del("Content-Disposition")
		return err
	}
	a.log.Error("download interrupted", "route", c.FullPath(), "error", describe(err))
	panic(http.ErrAbortHandler)
}
