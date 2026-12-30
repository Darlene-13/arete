package handlers

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
	"uuid"

	"github.com/gin-gonic/gin"

	"github.com/Darlene-13/arete/internal/civil"
	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/middleware"
	"github.com/Darlene-13/arete/internal/models"
	"github.com/Darlene-13/arete/internal/postgres/db"
	"github.com/Darlene-13/arete/internal/templates"
)

func pathEscape(s string) string { return url.PathEscape(s) }

func (h *Handlers) JournalListHandler(c *gin.Context) error {
	ctx, u := c.Request.Context(), middleware.Owner(c)
	f := models.JournalFilter{Type: query(c, "type"), Query: query(c, "q"), Tag: query(c, "tag"), Page: pageNumber(c)}
	if m, err := time.Parse("2006-01", c.Query("month")); err == nil {
		end := m.AddDate(0, 1, 0)
		f.From, f.To = &m, &end
	}
	f.HideDrafts = f.Type == nil && f.Query == nil && f.Tag == nil && f.From == nil
	rows, more, err := h.journal.List(ctx, u.ID, f)
	if err != nil {
		return err
	}
	months, err := h.journal.Months(ctx, u.ID)
	if err != nil {
		return err
	}
	var drafts []db.ListJournalEntriesRow
	if f.HideDrafts && f.Page == 0 {
		if drafts, err = h.journal.Drafts(ctx, u.ID); err != nil {
			return err
		}
	}
	q := url.Values{}
	for _, k := range []string{"type", "q", "tag", "month"} {
		if v := c.Query(k); v != "" {
			q.Set(k, v)
		}
	}
	base := "/journal?"
	if len(q) > 0 {
		base += q.Encode() + "&"
	}
	return h.show(c, "Journal", "journal", templates.JournalList(templates.JournalListData{User: u, Page: f.Page, More: more, Entries: rows, Drafts: drafts, Months: months,
		Type: c.Query("type"), Month: c.Query("month"), Query: c.Query("q"), Tag: c.Query("tag"), Base: base, Filtered: len(q) > 0}))
}

func (h *Handlers) JournalNewHandler(c *gin.Context) error {
	day := middleware.Owner(c).Today()
	if d, err := civil.Parse(c.Query("day")); err == nil {
		day = d
	}
	kind := c.Query("type")
	if !slices.Contains(models.JournalTypes, kind) {
		kind = "free"
	}
	return h.show(c, "Write", journalNav(kind), templates.JournalEditor(templates.JournalForm{ID: uuid.NewV7().String(), Type: kind, Day: day, Draft: true}))
}

func (h *Handlers) JournalReadHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	ctx, u := c.Request.Context(), middleware.Owner(c)
	e, err := h.journal.Get(ctx, u.ID, id)
	if err != nil {
		return err
	}
	tags, linked, err := h.shared(c, id)
	if err != nil {
		return err
	}
	return h.show(c, titleOrDay(e.Title, e.Day), journalNav(e.EntryType), templates.JournalRead(templates.Page{User: u}, e, tags, linked))
}

func journalNav(kind string) string {
	if kind == models.JournalStoic {
		return "stoic"
	}
	return "journal"
}

func titleOrDay(title string, day time.Time) string {
	if title == "" {
		return day.Format("2 January 2006")
	}
	return title
}

func (h *Handlers) JournalEditHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	e, err := h.journal.Get(c.Request.Context(), middleware.Owner(c).ID, id)
	if err != nil {
		return err
	}
	tags, err := h.entities.Tags(c.Request.Context(), id)
	if err != nil {
		return err
	}
	return h.show(c, "Edit", journalNav(e.EntryType), templates.JournalEditor(templates.JournalForm{ID: id.String(), Title: e.Title, Type: e.EntryType, Day: e.Day,
		Tags: strings.Join(tags, ", "), Body: e.BodyMd, Version: int(e.Version), Draft: e.Draft}))
}

func (h *Handlers) JournalSaveHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	f := newForm(c)
	in := models.JournalInput{ID: id, Title: strings.TrimSpace(f.text("title")), Type: f.text("type"), Day: f.mustDay("day"), Body: f.text("body"),
		Tags: models.ParseTags(f.text("tags")), Version: f.version(), Overwrite: f.text("overwrite") == "1", Draft: f.text("draft") == "1"}
	var version int32
	if err = f.bad.Err(); err == nil {
		version, err = h.journal.Save(c.Request.Context(), middleware.Owner(c).ID, in)
	}
	if wantsJSON(c) {
		if errors.Is(err, fault.ErrConflict) {
			c.JSON(http.StatusConflict, gin.H{"version": version})
			return nil
		}
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, gin.H{"version": version, "saved": time.Now().In(middleware.Owner(c).Loc).Format("15:04")})
		return nil
	}
	var invalid fault.Invalid
	form := templates.JournalForm{ID: id.String(), Title: in.Title, Type: in.Type, Day: in.Day, Tags: strings.Join(in.Tags, ", "), Body: in.Body, Version: int(in.Version), Draft: in.Draft}
	switch {
	case errors.Is(err, fault.ErrConflict):
		form.Version, form.Overwrite = int(version), true
		form.Alert = "This entry was changed elsewhere after you opened it. Your text is below. Saving again keeps yours, and the other version stays in the entry’s history."
		return h.showStatus(c, http.StatusConflict, "Edit", journalNav(in.Type), templates.JournalEditor(form))
	case errors.As(err, &invalid):
		form.Alert = invalid.Error()
		if form.Day.IsZero() {
			form.Day = middleware.Owner(c).Today()
		}
		return h.showStatus(c, http.StatusUnprocessableEntity, "Edit", journalNav(in.Type), templates.JournalEditor(form))
	case err != nil:
		return err
	}
	if in.Draft {
		return h.goTo(c, form.Home(), "Draft saved.")
	}
	return h.goTo(c, "/journal/"+id.String(), "")
}

func (h *Handlers) JournalMarkdownHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	e, err := h.journal.Get(c.Request.Context(), middleware.Owner(c).ID, id)
	if err != nil {
		return err
	}
	tags, err := h.entities.Tags(c.Request.Context(), id)
	if err != nil {
		return err
	}
	attachment(c, "text/markdown; charset=utf-8", models.JournalFileName(e.Day, e.Title, e.ID))
	_, err = io.WriteString(c.Writer, models.JournalMarkdown(e.Title, e.EntryType, e.Day, tags, e.BodyMd))
	return err
}

func (h *Handlers) JournalExportHandler(c *gin.Context) error {
	attachment(c, "application/zip", "arete-journal-"+middleware.Owner(c).Today().Format(civil.Layout)+".zip")
	return h.streamed(c, h.export.JournalMarkdown(c.Request.Context(), c.Writer, middleware.Owner(c).ID))
}

func (h *Handlers) JournalHistoryHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	ctx, u := c.Request.Context(), middleware.Owner(c)
	e, err := h.journal.Get(ctx, u.ID, id)
	if err != nil {
		return err
	}
	rows, err := h.journal.Revisions(ctx, u.ID, id)
	if err != nil {
		return err
	}
	return h.show(c, "History", "journal", templates.JournalHistory(templates.Page{User: u}, e, rows))
}

func (h *Handlers) JournalRevisionHandler(c *gin.Context) error {
	id, err1 := param(c, "id")
	rev, err2 := param(c, "revision")
	if err := errors.Join(err1, err2); err != nil {
		return err
	}
	ctx, u := c.Request.Context(), middleware.Owner(c)
	e, err := h.journal.Get(ctx, u.ID, id)
	if err != nil {
		return err
	}
	r, err := h.journal.Revision(ctx, u.ID, id, rev)
	if err != nil {
		return err
	}
	return h.show(c, "Earlier version", "journal", templates.JournalRevision(templates.Page{User: u}, e, r))
}

func (h *Handlers) JournalRestoreHandler(c *gin.Context) error {
	id, err1 := param(c, "id")
	rev, err2 := param(c, "revision")
	if err := errors.Join(err1, err2); err != nil {
		return err
	}
	if err := h.journal.RestoreRevision(c.Request.Context(), middleware.Owner(c).ID, id, rev); err != nil {
		return err
	}
	return h.goTo(c, "/journal/"+id.String(), "Restored. The text it replaced is in the history.")
}
