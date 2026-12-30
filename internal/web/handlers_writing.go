package web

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
	"github.com/Darlene-13/arete/internal/entity"
	"github.com/Darlene-13/arete/internal/export"
	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/journal"
	"github.com/Darlene-13/arete/internal/notes"
	"github.com/Darlene-13/arete/internal/web/views"
)

const changedElsewhere = "This was changed elsewhere after you opened it. Saving again will replace that version."

func pathEscape(s string) string { return url.PathEscape(s) }

func (a *App) journalList(c *gin.Context) error {
	ctx, u := c.Request.Context(), user(c)
	f := journal.Filter{Type: query(c, "type"), Query: query(c, "q"), Tag: query(c, "tag"), Page: pageNumber(c)}
	if m, err := time.Parse("2006-01", c.Query("month")); err == nil {
		end := m.AddDate(0, 1, 0)
		f.From, f.To = &m, &end
	}
	rows, more, err := a.journal.List(ctx, u.ID, f)
	if err != nil {
		return err
	}
	months, err := a.journal.Months(ctx, u.ID)
	if err != nil {
		return err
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
	return a.show(c, "Journal", "journal", views.JournalList(views.JournalListData{Page: f.Page, More: more, Entries: rows, Months: months,
		Type: c.Query("type"), Month: c.Query("month"), Query: c.Query("q"), Tag: c.Query("tag"), Base: base, Filtered: len(q) > 0}))
}

func (a *App) journalNew(c *gin.Context) error {
	day := user(c).Today()
	if d, err := civil.Parse(c.Query("day")); err == nil {
		day = d
	}
	kind := c.Query("type")
	if !slices.Contains(journal.Types, kind) {
		kind = "free"
	}
	return a.show(c, "Write", "journal", views.JournalEditor(views.JournalForm{ID: uuid.NewV7().String(), Type: kind, Day: day}))
}

func (a *App) journalRead(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	ctx, u := c.Request.Context(), user(c)
	e, err := a.journal.Get(ctx, u.ID, id)
	if err != nil {
		return err
	}
	tags, linked, err := a.shared(c, id)
	if err != nil {
		return err
	}
	return a.show(c, titleOrDay(e.Title, e.Day), "journal", views.JournalRead(views.Page{User: u}, e, tags, linked))
}

func titleOrDay(title string, day time.Time) string {
	if title == "" {
		return day.Format("2 January 2006")
	}
	return title
}

func (a *App) journalEdit(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	e, err := a.journal.Get(c.Request.Context(), user(c).ID, id)
	if err != nil {
		return err
	}
	tags, err := a.entities.Tags(c.Request.Context(), id)
	if err != nil {
		return err
	}
	return a.show(c, "Edit", "journal", views.JournalEditor(views.JournalForm{ID: id.String(), Title: e.Title, Type: e.EntryType, Day: e.Day,
		Tags: strings.Join(tags, ", "), Body: e.BodyMd, Version: int(e.Version)}))
}

func (a *App) journalSave(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	f := newForm(c)
	in := journal.Input{ID: id, Title: strings.TrimSpace(f.text("title")), Type: f.text("type"), Day: f.mustDay("day"), Body: f.text("body"),
		Tags: entity.ParseTags(f.text("tags")), Version: f.version(), Overwrite: f.text("overwrite") == "1"}
	var version int32
	if err = f.bad.Err(); err == nil {
		version, err = a.journal.Save(c.Request.Context(), user(c).ID, in)
	}
	if wantsJSON(c) {
		if errors.Is(err, fault.Conflict) {
			c.JSON(http.StatusConflict, gin.H{"version": version})
			return nil
		}
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, gin.H{"version": version, "saved": time.Now().In(user(c).Loc).Format("15:04")})
		return nil
	}
	var invalid fault.Invalid
	form := views.JournalForm{ID: id.String(), Title: in.Title, Type: in.Type, Day: in.Day, Tags: strings.Join(in.Tags, ", "), Body: in.Body, Version: int(in.Version)}
	switch {
	case errors.Is(err, fault.Conflict):
		form.Version, form.Overwrite = int(version), true
		form.Alert = "This entry was changed elsewhere after you opened it. Your text is below. Saving again keeps yours, and the other version stays in the entry’s history."
		return a.showStatus(c, http.StatusConflict, "Edit", "journal", views.JournalEditor(form))
	case errors.As(err, &invalid):
		form.Alert = invalid.Error()
		if form.Day.IsZero() {
			form.Day = user(c).Today()
		}
		return a.showStatus(c, http.StatusUnprocessableEntity, "Edit", "journal", views.JournalEditor(form))
	case err != nil:
		return err
	}
	return a.goTo(c, "/journal/"+id.String(), "")
}

func (a *App) journalMarkdown(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	e, err := a.journal.Get(c.Request.Context(), user(c).ID, id)
	if err != nil {
		return err
	}
	tags, err := a.entities.Tags(c.Request.Context(), id)
	if err != nil {
		return err
	}
	attachment(c, "text/markdown; charset=utf-8", export.FileName(e.Day, e.Title, e.ID))
	_, err = io.WriteString(c.Writer, export.Markdown(e.Title, e.EntryType, e.Day, tags, e.BodyMd))
	return err
}

func (a *App) journalExport(c *gin.Context) error {
	attachment(c, "application/zip", "arete-journal-"+user(c).Today().Format(civil.Layout)+".zip")
	return a.streamed(c, a.export.JournalMarkdown(c.Request.Context(), c.Writer, user(c).ID))
}

func (a *App) journalHistory(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	ctx, u := c.Request.Context(), user(c)
	e, err := a.journal.Get(ctx, u.ID, id)
	if err != nil {
		return err
	}
	rows, err := a.journal.Revisions(ctx, u.ID, id)
	if err != nil {
		return err
	}
	return a.show(c, "History", "journal", views.JournalHistory(views.Page{User: u}, e, rows))
}

func (a *App) journalRevision(c *gin.Context) error {
	id, err1 := param(c, "id")
	rev, err2 := param(c, "revision")
	if err := errors.Join(err1, err2); err != nil {
		return err
	}
	ctx, u := c.Request.Context(), user(c)
	e, err := a.journal.Get(ctx, u.ID, id)
	if err != nil {
		return err
	}
	r, err := a.journal.Revision(ctx, u.ID, id, rev)
	if err != nil {
		return err
	}
	return a.show(c, "Earlier version", "journal", views.JournalRevision(views.Page{User: u}, e, r))
}

func (a *App) journalRestore(c *gin.Context) error {
	id, err1 := param(c, "id")
	rev, err2 := param(c, "revision")
	if err := errors.Join(err1, err2); err != nil {
		return err
	}
	if err := a.journal.RestoreRevision(c.Request.Context(), user(c).ID, id, rev); err != nil {
		return err
	}
	return a.goTo(c, "/journal/"+id.String(), "Restored. The text it replaced is in the history.")
}

func (a *App) noteList(c *gin.Context) error {
	ctx, u := c.Request.Context(), user(c)
	page := pageNumber(c)
	rows, more, err := a.notes.List(ctx, u.ID, query(c, "type"), page)
	if err != nil {
		return err
	}
	tags, err := a.entities.TagsInUse(ctx, u.ID)
	if err != nil {
		return err
	}
	return a.show(c, "Thinker’s Room", "thinking", views.NoteList(views.NoteListData{Page: page, More: more, Type: c.Query("type"), Notes: rows, Tags: tags}))
}

func (a *App) noteNew(c *gin.Context) error {
	f := views.NoteForm{Action: "/thinking", Cancel: "/thinking", In: notes.Input{Type: c.Query("type")}}
	if !slices.Contains(notes.Types, f.In.Type) {
		f.In.Type = "idea"
	}
	if id, err := uuid.Parse(c.Query("about")); err == nil {
		e, err := a.entities.Get(c.Request.Context(), user(c).ID, id)
		if err != nil {
			return err
		}
		f.About, f.Cancel = id.String(), entityPath(e.Kind, id)
	}
	return a.show(c, "New note", "thinking", views.NoteEditor(f))
}

func noteInput(f *form) notes.Input {
	return notes.Input{Title: f.text("title"), Type: f.text("type"), Body: f.text("body"), Source: f.text("source"), Locator: f.text("locator"),
		Tags: entity.ParseTags(f.text("tags")), Version: f.version(), About: f.id("about")}
}

func (a *App) noteCreate(c *gin.Context) error {
	f := newForm(c)
	in := noteInput(f)
	var id uuid.UUID
	err := f.bad.Err()
	if err == nil {
		id, err = a.notes.Create(c.Request.Context(), user(c).ID, in)
	}
	var invalid fault.Invalid
	if errors.As(err, &invalid) {
		return a.showStatus(c, http.StatusUnprocessableEntity, "New note", "thinking", views.NoteEditor(views.NoteForm{Action: "/thinking", Cancel: "/thinking",
			In: in, Tags: strings.Join(in.Tags, ", "), About: c.PostForm("about"), Errors: invalid, Alert: invalid.Error()}))
	}
	if err != nil {
		return err
	}
	if in.About != nil {
		e, err := a.entities.Get(c.Request.Context(), user(c).ID, *in.About)
		if err != nil {
			return err
		}
		return a.goTo(c, entityPath(e.Kind, e.ID), "Note added.")
	}
	return a.goTo(c, "/thinking/"+id.String(), "")
}

func (a *App) capture(c *gin.Context) error {
	id, err := a.notes.Create(c.Request.Context(), user(c).ID, notes.Input{Type: "capture", Body: newForm(c).text("body")})
	if err != nil {
		return err
	}
	if isHTMX(c) {
		a.page(c, http.StatusOK, views.CaptureForm(id.String()))
		return nil
	}
	a.flash(c, "Captured.", "")
	return a.done(c, "/")
}

func (a *App) noteRead(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	n, err := a.notes.Get(c.Request.Context(), user(c).ID, id)
	if err != nil {
		return err
	}
	tags, linked, err := a.shared(c, id)
	if err != nil {
		return err
	}
	return a.show(c, n.Title, "thinking", views.NoteRead(views.Page{User: user(c)}, n, tags, linked))
}

func (a *App) noteEdit(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	n, err := a.notes.Get(c.Request.Context(), user(c).ID, id)
	if err != nil {
		return err
	}
	tags, err := a.entities.Tags(c.Request.Context(), id)
	if err != nil {
		return err
	}
	in := notes.Input{ID: id, Title: n.Title, Type: n.NoteType, Body: n.BodyMd, Version: n.Version}
	if n.SourceUrl != nil {
		in.Source = *n.SourceUrl
	}
	if n.Locator != nil {
		in.Locator = *n.Locator
	}
	path := "/thinking/" + id.String()
	return a.show(c, "Edit note", "thinking", views.NoteEditor(views.NoteForm{Action: path, Cancel: path, In: in, Tags: strings.Join(tags, ", ")}))
}

func (a *App) noteUpdate(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	f := newForm(c)
	in := noteInput(f)
	in.ID = id
	if err = f.bad.Err(); err == nil {
		err = a.notes.Update(c.Request.Context(), user(c).ID, in)
	}
	path := "/thinking/" + id.String()
	if status, alert, invalid := a.retry(c, err, id, &in.Version); status != 0 {
		return a.showStatus(c, status, "Edit note", "thinking", views.NoteEditor(views.NoteForm{Action: path, Cancel: path, In: in,
			Tags: strings.Join(in.Tags, ", "), Errors: invalid, Alert: alert}))
	}
	if err != nil {
		return err
	}
	return a.goTo(c, path, "")
}

func (a *App) retry(c *gin.Context, err error, id uuid.UUID, version *int32) (status int, alert string, invalid fault.Invalid) {
	if errors.As(err, &invalid) {
		return http.StatusUnprocessableEntity, invalid.Error(), invalid
	}
	if errors.Is(err, fault.Conflict) {
		if e, getErr := a.entities.Get(c.Request.Context(), user(c).ID, id); getErr == nil {
			*version = e.Version
			return http.StatusConflict, changedElsewhere, nil
		}
	}
	return 0, "", nil
}
