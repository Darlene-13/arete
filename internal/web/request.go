package web

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"uuid"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Darlene-13/arete/internal/civil"
	"github.com/Darlene-13/arete/internal/fault"
)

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

func param(c *gin.Context, name string) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Param(name))
	if err != nil {
		return id, fault.NotFound
	}
	return id, nil
}

type form struct {
	c   *gin.Context
	bad fault.Invalid
}

func newForm(c *gin.Context) *form { return &form{c, fault.Invalid{}} }

func (f *form) text(name string) string { return strings.ReplaceAll(f.c.PostForm(name), "\r\n", "\n") }

func (f *form) day(name string) *time.Time {
	s := f.c.PostForm(name)
	if s == "" {
		return nil
	}
	d, err := civil.Parse(s)
	if err != nil || d.Year() < 1000 || d.Year() > 9999 {
		f.bad[name] = "Enter a date as year-month-day."
		return nil
	}
	return &d
}

func (f *form) mustDay(name string) time.Time {
	if d := f.day(name); d != nil {
		return *d
	}
	return time.Time{}
}

func (f *form) number(name string) *int32 {
	s := strings.TrimSpace(f.c.PostForm(name))
	if s == "" {
		return nil
	}
	n, err := strconv.ParseInt(s, 10, 32)
	if err != nil {
		f.bad[name] = "Enter a whole number."
		return nil
	}
	v := int32(n)
	return &v
}

func (f *form) small(name string) *int16 {
	n := f.number(name)
	if n == nil || *n == 0 {
		return nil
	}
	if *n < -100 || *n > 100 {
		f.bad[name] = "That number is out of range."
		return nil
	}
	v := int16(*n)
	return &v
}

func (f *form) integer(name string) int {
	if n := f.number(name); n != nil {
		return int(*n)
	}
	return 0
}

func (f *form) version() int32 { return int32(f.integer("version")) }

func (f *form) id(name string) *uuid.UUID {
	s := f.c.PostForm(name)
	if s == "" {
		return nil
	}
	id, err := uuid.Parse(s)
	if err != nil {
		f.bad[name] = "Choose an item from the list."
		return nil
	}
	return &id
}

func query(c *gin.Context, name string) *string {
	if v := strings.TrimSpace(c.Query(name)); v != "" {
		return &v
	}
	return nil
}

func pageNumber(c *gin.Context) int {
	n, err := strconv.Atoi(c.Query("page"))
	if err != nil || n < 0 || n > 100_000 {
		return 0
	}
	return n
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

func (a *App) done(c *gin.Context, fallback string) error {
	if isHTMX(c) {
		c.Status(http.StatusNoContent)
		c.Writer.WriteHeaderNow()
		return nil
	}
	c.Redirect(http.StatusSeeOther, back(c, fallback))
	return nil
}

func (a *App) goTo(c *gin.Context, path, notice string) error {
	if notice != "" {
		a.flash(c, notice, "")
	}
	c.Redirect(http.StatusSeeOther, path)
	return nil
}

const flashCookie = "arete_flash"

func (a *App) flash(c *gin.Context, notice, alert string) {
	enc := base64.RawURLEncoding.EncodeToString
	http.SetCookie(c.Writer, &http.Cookie{Name: flashCookie, Value: enc([]byte(notice)) + "." + enc([]byte(alert)), Path: "/", MaxAge: 60,
		HttpOnly: true, Secure: !a.cfg.Development, SameSite: http.SameSiteLaxMode})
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
