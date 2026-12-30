package web

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Darlene-13/arete/internal/auth"
	"github.com/Darlene-13/arete/internal/civil"
	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/web/views"
)

func (a *App) loginForm(c *gin.Context) error {
	exists, err := a.auth.OwnerExists(c.Request.Context())
	if err != nil {
		return err
	}
	if !exists {
		return a.goTo(c, "/setup", "")
	}
	a.page(c, http.StatusOK, views.Bare("Sign in", views.Login("", localPath(c.Query("next"), "/"), "")))
	return nil
}

func (a *App) login(c *gin.Context) error {
	email, next := c.PostForm("email"), localPath(c.PostForm("next"), "/")
	token, err := a.auth.Login(c.Request.Context(), email, c.PostForm("password"), a.clientIP(c), c.Request.UserAgent())
	status := http.StatusUnauthorized
	switch {
	case errors.Is(err, auth.ErrThrottled):
		status = http.StatusTooManyRequests
		c.Header("Retry-After", "900")
		fallthrough
	case errors.Is(err, auth.ErrBadCredentials):
		msg := "That email and password don’t match."
		if status == http.StatusTooManyRequests {
			msg = "Too many attempts. Wait fifteen minutes, then try again."
		}
		a.page(c, status, views.Bare("Sign in", views.Login(email, next, msg)))
		return nil
	case err != nil:
		return err
	}
	a.setSession(c, token, int((90 * 24 * time.Hour).Seconds()))
	return a.goTo(c, next, "")
}

func (a *App) logout(c *gin.Context) error {
	if err := a.auth.Logout(c.Request.Context(), a.sessionToken(c)); err != nil {
		return err
	}
	a.setSession(c, "", -1)
	return a.goTo(c, "/login", "")
}

func (a *App) setupForm(c *gin.Context) error {
	exists, err := a.auth.OwnerExists(c.Request.Context())
	if err != nil {
		return err
	}
	if exists {
		return a.goTo(c, "/login", "")
	}
	if !a.auth.SetupEnabled() {
		a.page(c, http.StatusServiceUnavailable, views.Bare("Setup", views.SetupUnavailable(
			fmt.Sprintf("Set SETUP_TOKEN to a secret of at least %d characters in your hosting settings, redeploy, then come back to this page.", auth.MinSetupToken))))
		return nil
	}
	a.page(c, http.StatusOK, views.Bare("Setup", views.Setup(views.SetupForm{})))
	return nil
}

func (a *App) setup(c *gin.Context) error {
	in := auth.SetupInput{Token: c.PostForm("token"), Email: c.PostForm("email"), Name: c.PostForm("name"), Password: c.PostForm("password"), Timezone: c.PostForm("timezone")}
	err := a.auth.Setup(c.Request.Context(), in, a.clientIP(c))
	f := views.SetupForm{Email: in.Email, Name: in.Name, Timezone: in.Timezone}
	var invalid fault.Invalid
	switch {
	case errors.Is(err, auth.ErrSetupClosed):
		return a.goTo(c, "/login", "")
	case errors.Is(err, auth.ErrThrottled):
		f.Alert = "Too many attempts. Wait fifteen minutes, then try again."
		a.page(c, http.StatusTooManyRequests, views.Bare("Setup", views.Setup(f)))
		return nil
	case errors.As(err, &invalid):
		f.Errors = invalid
		a.page(c, http.StatusUnprocessableEntity, views.Bare("Setup", views.Setup(f)))
		return nil
	case err != nil:
		return err
	}
	a.page(c, http.StatusOK, views.Bare("Sign in", views.Login(in.Email, "/", "")))
	return nil
}

func (a *App) settings(c *gin.Context) error {
	n, err := a.auth.SessionCount(c.Request.Context(), user(c))
	if err != nil {
		return err
	}
	return a.show(c, "Settings", "settings", views.Settings(views.Page{User: user(c)}, n))
}

func (a *App) settingsProfile(c *gin.Context) error {
	f := newForm(c)
	hour := f.integer("day_starts_at")
	if err := f.bad.Err(); err != nil {
		return err
	}
	if err := a.auth.UpdateProfile(c.Request.Context(), user(c), f.text("name"), c.PostForm("timezone"), hour); err != nil {
		return err
	}
	return a.goTo(c, "/settings", "Saved.")
}

func (a *App) settingsPassword(c *gin.Context) error {
	err := a.auth.ChangePassword(c.Request.Context(), user(c), c.PostForm("current"), c.PostForm("next"), a.sessionToken(c), a.clientIP(c))
	if errors.Is(err, auth.ErrThrottled) {
		return fault.Invalid{"current": "Too many attempts. Wait fifteen minutes, then try again."}
	}
	if err != nil {
		return err
	}
	return a.goTo(c, "/settings", "Password changed. Other devices have been signed out.")
}

func (a *App) settingsSessions(c *gin.Context) error {
	if _, err := a.auth.LogoutOthers(c.Request.Context(), user(c), a.sessionToken(c)); err != nil {
		return err
	}
	return a.goTo(c, "/settings", "Other devices have been signed out.")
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
