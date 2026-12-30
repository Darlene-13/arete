package handlers

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"uuid"

	"github.com/a-h/templ"
	"github.com/gin-gonic/gin"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/middleware"
	"github.com/Darlene-13/arete/internal/templates"
)

func (h *Handlers) Handle(fn func(*gin.Context) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := fn(c); err != nil {
			h.Fail(c, err)
		}
	}
}

func (h *Handlers) Fail(c *gin.Context, err error) {
	var invalid fault.Invalid
	status, message := http.StatusInternalServerError, "Something went wrong on our side. Nothing you had already saved is affected."
	switch {
	case errors.As(err, &invalid):
		status, message = http.StatusUnprocessableEntity, invalid.Error()
	case errors.Is(err, fault.ErrNotFound):
		status, message = http.StatusNotFound, "This isn't here. It may have been moved to the trash."
	case errors.Is(err, fault.ErrConflict):
		status, message = http.StatusConflict, "This changed on another device since you opened it. Reload to see the latest version."
	case errors.Is(err, context.Canceled):
		c.Abort()
		return
	default:
		h.log.Error("request failed", "route", c.FullPath(), "error", describe(err))
	}
	if c.Writer.Written() {
		c.Abort()
		return
	}
	switch {
	case wantsJSON(c):
		c.JSON(status, gin.H{"message": message})
	case isHTMX(c):
		c.String(status, message)
	case status == http.StatusUnprocessableEntity && c.Request.Method == http.MethodPost:
		h.flash(c, "", message)
		c.Redirect(http.StatusSeeOther, back(c, "/command-centre"))
	default:
		h.page(c, status, templates.Error(status, message))
	}
}

func (h *Handlers) page(c *gin.Context, status int, component templ.Component) {
	var buf bytes.Buffer
	if err := component.Render(c.Request.Context(), &buf); err != nil {
		h.log.Error("render", "route", c.FullPath(), "error", err)
		c.String(http.StatusInternalServerError, "This page could not be displayed.")
		return
	}
	c.Data(status, "text/html; charset=utf-8", buf.Bytes())
}

func (h *Handlers) show(c *gin.Context, title, nav string, body templ.Component) error {
	return h.showStatus(c, http.StatusOK, title, nav, body)
}

func (h *Handlers) showStatus(c *gin.Context, status int, title, nav string, body templ.Component) error {
	notice, alert := takeFlash(c, h.secure)
	h.page(c, status, templates.Layout(templates.Page{Title: title, Nav: nav, User: middleware.Owner(c), Notice: notice, Alert: alert}, body))
	return nil
}

func isHTMX(c *gin.Context) bool { return c.GetHeader("HX-Request") == "true" }

func wantsJSON(c *gin.Context) bool { return c.GetHeader("Accept") == "application/json" }

func all(fns ...func() error) error {
	errs := make([]error, len(fns))
	var wg sync.WaitGroup
	for i, fn := range fns {
		wg.Go(func() { errs[i] = fn() })
	}
	wg.Wait()
	return errors.Join(errs...)
}

func attachment(c *gin.Context, contentType, name string) {
	c.Header("Content-Type", contentType)
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename*=UTF-8''%s", pathEscape(name)))
}

func (h *Handlers) streamed(c *gin.Context, err error) error {
	if err == nil {
		return nil
	}
	if !c.Writer.Written() {
		c.Writer.Header().Del("Content-Disposition")
		return err
	}
	h.log.Error("download interrupted", "route", c.FullPath(), "error", describe(err))
	panic(http.ErrAbortHandler)
}

const changedElsewhere = "This was changed elsewhere after you opened it. Saving again will replace that version."

func (h *Handlers) retry(c *gin.Context, err error, id uuid.UUID, version *int32) (status int, alert string, invalid fault.Invalid) {
	if errors.As(err, &invalid) {
		return http.StatusUnprocessableEntity, invalid.Error(), invalid
	}
	if errors.Is(err, fault.ErrConflict) {
		if e, getErr := h.entities.Get(c.Request.Context(), middleware.Owner(c).ID, id); getErr == nil {
			*version = e.Version
			return http.StatusConflict, changedElsewhere, nil
		}
	}
	return 0, "", nil
}

func describe(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return fmt.Sprintf("postgres %s on %s.%s", pgErr.Code, pgErr.TableName, pgErr.ConstraintName)
	}
	var connErr *pgconn.ConnectError
	if errors.As(err, &connErr) {
		return "could not connect to the database"
	}
	return fmt.Sprintf("%T: %v", err, err)
}

func localPath(s, fallback string) string {
	u, err := url.Parse(s)
	if err != nil || u.Scheme != "" || u.Host != "" || !strings.HasPrefix(s, "/") || strings.HasPrefix(s, "//") || strings.ContainsAny(s, "\\\r\n") {
		return fallback
	}
	return s
}

func back(c *gin.Context, fallback string) string {
	u, err := url.Parse(c.GetHeader("Referer"))
	if err != nil || u.Host != c.Request.Host {
		return fallback
	}
	return localPath(u.RequestURI(), fallback)
}

func (h *Handlers) done(c *gin.Context, fallback string) error {
	if isHTMX(c) {
		c.Status(http.StatusNoContent)
		c.Writer.WriteHeaderNow()
		return nil
	}
	c.Redirect(http.StatusSeeOther, back(c, fallback))
	return nil
}

func (h *Handlers) goTo(c *gin.Context, path, notice string) error {
	if notice != "" {
		h.flash(c, notice, "")
	}
	c.Redirect(http.StatusSeeOther, path)
	return nil
}

const flashCookie = "arete_flash"

func (h *Handlers) flash(c *gin.Context, notice, alert string) {
	enc := base64.RawURLEncoding.EncodeToString
	http.SetCookie(c.Writer, &http.Cookie{Name: flashCookie, Value: enc([]byte(notice)) + "." + enc([]byte(alert)), Path: "/", MaxAge: 60,
		HttpOnly: true, Secure: h.secure, SameSite: http.SameSiteLaxMode})
}

func takeFlash(c *gin.Context, secure bool) (notice, alert string) {
	ck, err := c.Request.Cookie(flashCookie)
	if err != nil {
		return "", ""
	}
	http.SetCookie(c.Writer, &http.Cookie{Name: flashCookie, Path: "/", MaxAge: -1, HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode})
	n, al, _ := strings.Cut(ck.Value, ".")
	nb, err1 := base64.RawURLEncoding.DecodeString(n)
	ab, err2 := base64.RawURLEncoding.DecodeString(al)
	if errors.Join(err1, err2) != nil {
		return "", ""
	}
	return string(nb), string(ab)
}
