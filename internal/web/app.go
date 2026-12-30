package web

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/gin-gonic/gin"

	"github.com/Darlene-13/arete/internal/auth"
	"github.com/Darlene-13/arete/internal/chronicle"
	"github.com/Darlene-13/arete/internal/config"
	"github.com/Darlene-13/arete/internal/database"
	"github.com/Darlene-13/arete/internal/entity"
	"github.com/Darlene-13/arete/internal/export"
	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/goals"
	"github.com/Darlene-13/arete/internal/journal"
	"github.com/Darlene-13/arete/internal/learning"
	"github.com/Darlene-13/arete/internal/library"
	"github.com/Darlene-13/arete/internal/notes"
	"github.com/Darlene-13/arete/internal/web/views"
)

type App struct {
	cfg       config.Config
	log       *slog.Logger
	auth      *auth.Service
	entities  *entity.Service
	journal   *journal.Service
	notes     *notes.Service
	goals     *goals.Service
	chronicle *chronicle.Service
	library   *library.Service
	learning  *learning.Service
	export    *export.Service
}

func New(cfg config.Config, log *slog.Logger, store *database.Store, public fs.FS) http.Handler {
	a := &App{cfg: cfg, log: log,
		auth: auth.New(store, cfg.SetupToken), entities: entity.New(store), journal: journal.New(store), notes: notes.New(store),
		goals: goals.New(store), chronicle: chronicle.New(store), library: library.New(store), learning: learning.New(store), export: export.New(store)}

	guard := http.NewCrossOriginProtection()
	guard.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "This request came from another site and was refused.", http.StatusForbidden)
	}))
	return guard.Handler(limitBody(a.routes(public)))
}

func (a *App) routes(public fs.FS) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.HandleMethodNotAllowed = true
	r.Use(a.observe, securityHeaders(a.cfg.Development))
	r.NoRoute(a.public(public))
	r.NoMethod(func(c *gin.Context) {
		a.page(c, http.StatusMethodNotAllowed, views.Error(405, "That action isn't available here."))
	})

	r.GET("/healthz", func(c *gin.Context) { c.String(http.StatusOK, "ok") })
	r.GET("/login", a.h(a.loginForm))
	r.POST("/login", a.h(a.login))
	r.GET("/setup", a.h(a.setupForm))
	r.POST("/setup", a.h(a.setup))

	p := r.Group("/", a.requireOwner)
	p.POST("/logout", a.h(a.logout))
	p.GET("/", a.h(a.home))

	p.GET("/journal", a.h(a.journalList))
	p.GET("/journal/new", a.h(a.journalNew))
	p.GET("/journal/export", a.h(a.journalExport))
	p.GET("/journal/:id", a.h(a.journalRead))
	p.GET("/journal/:id/edit", a.h(a.journalEdit))
	p.POST("/journal/:id", a.h(a.journalSave))
	p.GET("/journal/:id/markdown", a.h(a.journalMarkdown))
	p.GET("/journal/:id/history", a.h(a.journalHistory))
	p.GET("/journal/:id/history/:revision", a.h(a.journalRevision))
	p.POST("/journal/:id/history/:revision", a.h(a.journalRestore))

	p.GET("/thinking", a.h(a.noteList))
	p.GET("/thinking/new", a.h(a.noteNew))
	p.POST("/thinking", a.h(a.noteCreate))
	p.POST("/capture", a.h(a.capture))
	p.GET("/thinking/:id", a.h(a.noteRead))
	p.GET("/thinking/:id/edit", a.h(a.noteEdit))
	p.POST("/thinking/:id", a.h(a.noteUpdate))

	p.GET("/goals", a.h(a.goalList))
	p.GET("/goals/new", a.h(a.goalNew))
	p.POST("/goals", a.h(a.goalCreate))
	p.GET("/goals/:id", a.h(a.goalRead))
	p.GET("/goals/:id/edit", a.h(a.goalEdit))
	p.POST("/goals/:id", a.h(a.goalUpdate))
	p.POST("/goals/:id/milestones", a.h(a.milestoneAdd))
	p.POST("/milestones/:id/toggle", a.h(a.milestoneToggle))
	p.POST("/milestones/:id/delete", a.h(a.milestoneDelete))
	p.GET("/tasks", a.h(a.taskList))
	p.POST("/tasks", a.h(a.taskAdd))
	p.GET("/tasks/:id/edit", a.h(a.taskEdit))
	p.POST("/tasks/:id", a.h(a.taskUpdate))
	p.POST("/tasks/:id/done", a.h(a.taskDone))
	p.POST("/tasks/:id/today", a.h(a.taskToday))
	p.POST("/tasks/:id/delete", a.h(a.taskDelete))
	p.GET("/habits", a.h(a.habitList))
	p.POST("/habits", a.h(a.habitAdd))
	p.POST("/habits/:id", a.h(a.habitRename))
	p.POST("/habits/:id/mark", a.h(a.habitMark))
	p.POST("/habits/:id/archive", a.h(a.habitArchive))
	p.POST("/habits/:id/delete", a.h(a.habitDelete))

	p.GET("/chronicle", a.h(a.chronicleMonth))
	p.GET("/chronicle/year/:year", a.h(a.chronicleYear))
	p.GET("/chronicle/day/:day", a.h(a.chronicleDay))
	p.POST("/chronicle/day/:day/ratings", a.h(a.chronicleRate))
	p.GET("/chronicle/events/new", a.h(a.eventNew))
	p.POST("/chronicle/events", a.h(a.eventCreate))
	p.GET("/chronicle/events/:id", a.h(a.eventEdit))
	p.POST("/chronicle/events/:id", a.h(a.eventUpdate))

	p.GET("/library", a.h(a.bookList))
	p.GET("/library/new", a.h(a.bookNew))
	p.POST("/library", a.h(a.bookCreate))
	p.GET("/library/:id", a.h(a.bookRead))
	p.GET("/library/:id/edit", a.h(a.bookEdit))
	p.POST("/library/:id", a.h(a.bookUpdate))
	p.POST("/library/:id/sessions", a.h(a.bookSession))
	p.POST("/reading-sessions/:id/delete", a.h(a.bookSessionDelete))

	p.GET("/learning", a.h(a.pathList))
	p.GET("/learning/new", a.h(a.pathNew))
	p.POST("/learning", a.h(a.pathCreate))
	p.GET("/learning/:id", a.h(a.pathRead))
	p.GET("/learning/:id/edit", a.h(a.pathEdit))
	p.POST("/learning/:id", a.h(a.pathUpdate))
	p.POST("/learning/:id/topics", a.h(a.topicAdd))
	p.POST("/learning/:id/resources", a.h(a.resourceAdd))
	p.POST("/resources/:id/toggle", a.h(a.resourceToggle))
	p.POST("/resources/:id/delete", a.h(a.resourceDelete))
	p.GET("/topics/:id", a.h(a.topicRead))
	p.POST("/topics/:id", a.h(a.topicRename))
	p.POST("/topics/:id/levels", a.h(a.topicLevel))
	p.POST("/topics/:id/sessions", a.h(a.topicStudy))
	p.POST("/topics/:id/review", a.h(a.topicReview))
	p.POST("/topic-levels/:id/delete", a.h(a.topicLevelDelete))
	p.POST("/study-sessions/:id/delete", a.h(a.studyDelete))

	p.GET("/entities/:id/links", a.h(a.linkSearch))
	p.POST("/entities/:id/links", a.h(a.linkAdd))
	p.POST("/entities/:id/links/:other/delete", a.h(a.linkDelete))
	p.POST("/entities/:id/trash", a.h(a.trash))
	p.POST("/entities/:id/restore", a.h(a.restore))
	p.POST("/entities/:id/destroy", a.h(a.destroy))
	p.GET("/trash", a.h(a.trashList))
	p.GET("/search", a.h(a.search))

	p.GET("/settings", a.h(a.settings))
	p.POST("/settings/profile", a.h(a.settingsProfile))
	p.POST("/settings/password", a.h(a.settingsPassword))
	p.POST("/settings/sessions", a.h(a.settingsSessions))
	p.GET("/settings/export", a.h(a.settingsExport))

	return r
}

func limitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 4<<20)
		next.ServeHTTP(w, r)
	})
}

func (a *App) observe(c *gin.Context) {
	start := time.Now()
	defer func() {
		if p := recover(); p != nil {
			if p == http.ErrAbortHandler {
				panic(p)
			}
			a.log.Error("panic", "route", c.FullPath(), "type", slog.AnyValue(p).Kind().String())
			if !c.Writer.Written() {
				a.page(c, http.StatusInternalServerError, views.Error(500, "Something went wrong on our side. Nothing you had already saved is affected."))
			}
			c.Abort()
		}
		if route := c.FullPath(); route != "" && route != "/healthz" {
			a.log.Info("request", "method", c.Request.Method, "route", route, "status", c.Writer.Status(), "ms", time.Since(start).Milliseconds())
		}
	}()
	c.Next()
}

func securityHeaders(development bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.Writer.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; font-src 'self'; connect-src 'self'; manifest-src 'self'; worker-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Permissions-Policy", "camera=(), geolocation=(), microphone=(), payment=()")
		h.Set("X-Robots-Tag", "noindex, nofollow")
		h.Set("Cache-Control", "private, no-store")
		if !development {
			h.Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains")
		}
	}
}

func (a *App) public(files fs.FS) gin.HandlerFunc {
	server := http.FileServerFS(files)
	return func(c *gin.Context) {
		name := strings.TrimPrefix(c.Request.URL.Path, "/")
		info, err := fs.Stat(files, name)
		if name == "" || !fs.ValidPath(name) || err != nil || info.IsDir() || (c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead) {
			a.page(c, http.StatusNotFound, views.Error(404, "There's nothing at this address."))
			return
		}
		cache := "no-cache"
		if c.Query("v") != "" || strings.HasPrefix(name, "static/fonts/") {
			cache = "public, max-age=31536000, immutable"
		}
		c.Header("Cache-Control", cache)
		c.Status(http.StatusOK)
		server.ServeHTTP(c.Writer, c.Request)
	}
}

func (a *App) cookieName() string {
	if a.cfg.Development {
		return "arete_session"
	}
	return "__Host-arete_session"
}

func (a *App) setSession(c *gin.Context, token string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{Name: a.cookieName(), Value: token, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: !a.cfg.Development, SameSite: http.SameSiteLaxMode})
}

func (a *App) sessionToken(c *gin.Context) string {
	ck, err := c.Request.Cookie(a.cookieName())
	if err != nil {
		return ""
	}
	return ck.Value
}

func (a *App) requireOwner(c *gin.Context) {
	u, err := a.auth.Authenticate(c.Request.Context(), a.sessionToken(c))
	if err == nil {
		c.Set("user", u)
		return
	}
	c.Abort()
	if !errors.Is(err, fault.NotFound) {
		a.fail(c, err)
		return
	}
	switch {
	case wantsJSON(c):
		c.JSON(http.StatusUnauthorized, gin.H{"message": "You have been signed out."})
	case isHTMX(c):
		c.Header("HX-Redirect", "/login")
		c.Status(http.StatusUnauthorized)
	case c.Request.Method == http.MethodGet && c.Request.URL.Path != "/":
		c.Redirect(http.StatusSeeOther, "/login?next="+url.QueryEscape(c.Request.URL.RequestURI()))
	default:
		c.Redirect(http.StatusSeeOther, "/login")
	}
}

func user(c *gin.Context) auth.User { return c.MustGet("user").(auth.User) }

func (a *App) clientIP(c *gin.Context) string {
	if a.cfg.ClientIPHeader != "" {
		if ip, _, _ := strings.Cut(c.GetHeader(a.cfg.ClientIPHeader), ","); ip != "" {
			return strings.TrimSpace(ip)
		}
	}
	return c.RemoteIP()
}

func isHTMX(c *gin.Context) bool { return c.GetHeader("HX-Request") == "true" }

func wantsJSON(c *gin.Context) bool { return c.GetHeader("Accept") == "application/json" }

func (a *App) page(c *gin.Context, status int, component templ.Component) {
	var buf bytes.Buffer
	if err := component.Render(c.Request.Context(), &buf); err != nil {
		a.log.Error("render", "route", c.FullPath(), "error", err)
		c.String(http.StatusInternalServerError, "This page could not be displayed.")
		return
	}
	c.Data(status, "text/html; charset=utf-8", buf.Bytes())
}

func (a *App) show(c *gin.Context, title, nav string, body templ.Component) error {
	return a.showStatus(c, http.StatusOK, title, nav, body)
}

func (a *App) showStatus(c *gin.Context, status int, title, nav string, body templ.Component) error {
	notice, alert := takeFlash(c, !a.cfg.Development)
	a.page(c, status, views.Layout(views.Page{Title: title, Nav: nav, User: user(c), Notice: notice, Alert: alert}, body))
	return nil
}

func (a *App) h(fn func(*gin.Context) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := fn(c); err != nil {
			a.fail(c, err)
		}
	}
}

func (a *App) fail(c *gin.Context, err error) {
	var invalid fault.Invalid
	status, message := http.StatusInternalServerError, "Something went wrong on our side. Nothing you had already saved is affected."
	switch {
	case errors.As(err, &invalid):
		status, message = http.StatusUnprocessableEntity, invalid.Error()
	case errors.Is(err, fault.NotFound):
		status, message = http.StatusNotFound, "This isn't here. It may have been moved to the trash."
	case errors.Is(err, fault.Conflict):
		status, message = http.StatusConflict, "This changed on another device since you opened it. Reload to see the latest version."
	case errors.Is(err, context.Canceled):
		c.Abort()
		return
	default:
		a.log.Error("request failed", "route", c.FullPath(), "error", describe(err))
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
		a.flash(c, "", message)
		c.Redirect(http.StatusSeeOther, back(c, "/"))
	default:
		a.page(c, status, views.Error(status, message))
	}
}
