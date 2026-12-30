package handlers

import (
	"errors"
	"net/http"
	"slices"
	"strings"
	"uuid"

	"github.com/gin-gonic/gin"

	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/middleware"
	"github.com/Darlene-13/arete/internal/models"
	"github.com/Darlene-13/arete/internal/templates"
)

func (h *Handlers) NoteListHandler(c *gin.Context) error {
	ctx, u := c.Request.Context(), middleware.Owner(c)
	page := pageNumber(c)
	rows, more, err := h.notes.List(ctx, u.ID, query(c, "type"), page)
	if err != nil {
		return err
	}
	tags, err := h.entities.TagsInUse(ctx, u.ID)
	if err != nil {
		return err
	}
	return h.show(c, "Thinker’s Room", "thinking", templates.NoteList(templates.NoteListData{Page: page, More: more, Type: c.Query("type"), Notes: rows, Tags: tags}))
}

func (h *Handlers) NoteNewHandler(c *gin.Context) error {
	f := templates.NoteForm{Action: "/thinking", Cancel: "/thinking", In: models.NoteInput{Type: c.Query("type")}}
	if !slices.Contains(models.NoteTypes, f.In.Type) {
		f.In.Type = "idea"
	}
	if id, err := uuid.Parse(c.Query("about")); err == nil {
		e, err := h.entities.Get(c.Request.Context(), middleware.Owner(c).ID, id)
		if err != nil {
			return err
		}
		f.About, f.Cancel = id.String(), entityPath(e.Kind, id)
	}
	return h.show(c, "New note", "thinking", templates.NoteEditor(f))
}

func noteInput(f *form) models.NoteInput {
	return models.NoteInput{Title: f.text("title"), Type: f.text("type"), Body: f.text("body"), Source: f.text("source"), Locator: f.text("locator"),
		Tags: models.ParseTags(f.text("tags")), Version: f.version(), About: f.id("about")}
}

func (h *Handlers) NoteCreateHandler(c *gin.Context) error {
	f := newForm(c)
	in := noteInput(f)
	var id uuid.UUID
	err := f.bad.Err()
	if err == nil {
		id, err = h.notes.Create(c.Request.Context(), middleware.Owner(c).ID, in)
	}
	var invalid fault.Invalid
	if errors.As(err, &invalid) {
		return h.showStatus(c, http.StatusUnprocessableEntity, "New note", "thinking", templates.NoteEditor(templates.NoteForm{Action: "/thinking", Cancel: "/thinking",
			In: in, Tags: strings.Join(in.Tags, ", "), About: c.PostForm("about"), Errors: invalid, Alert: invalid.Error()}))
	}
	if err != nil {
		return err
	}
	if in.About != nil {
		e, err := h.entities.Get(c.Request.Context(), middleware.Owner(c).ID, *in.About)
		if err != nil {
			return err
		}
		return h.goTo(c, entityPath(e.Kind, e.ID), "Note added.")
	}
	return h.goTo(c, "/thinking/"+id.String(), "")
}

func (h *Handlers) CaptureHandler(c *gin.Context) error {
	id, err := h.notes.Create(c.Request.Context(), middleware.Owner(c).ID, models.NoteInput{Type: "capture", Body: newForm(c).text("body")})
	if err != nil {
		return err
	}
	if isHTMX(c) {
		h.page(c, http.StatusOK, templates.CaptureForm(id.String()))
		return nil
	}
	h.flash(c, "Captured.", "")
	return h.done(c, "/command-centre")
}

func (h *Handlers) NoteReadHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	n, err := h.notes.Get(c.Request.Context(), middleware.Owner(c).ID, id)
	if err != nil {
		return err
	}
	tags, linked, err := h.shared(c, id)
	if err != nil {
		return err
	}
	return h.show(c, n.Title, "thinking", templates.NoteRead(templates.Page{User: middleware.Owner(c)}, n, tags, linked))
}

func (h *Handlers) NoteEditHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	n, err := h.notes.Get(c.Request.Context(), middleware.Owner(c).ID, id)
	if err != nil {
		return err
	}
	tags, err := h.entities.Tags(c.Request.Context(), id)
	if err != nil {
		return err
	}
	in := models.NoteInput{ID: id, Title: n.Title, Type: n.NoteType, Body: n.BodyMd, Version: n.Version}
	if n.SourceUrl != nil {
		in.Source = *n.SourceUrl
	}
	if n.Locator != nil {
		in.Locator = *n.Locator
	}
	path := "/thinking/" + id.String()
	return h.show(c, "Edit note", "thinking", templates.NoteEditor(templates.NoteForm{Action: path, Cancel: path, In: in, Tags: strings.Join(tags, ", ")}))
}

func (h *Handlers) NoteUpdateHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	f := newForm(c)
	in := noteInput(f)
	in.ID = id
	if err = f.bad.Err(); err == nil {
		err = h.notes.Update(c.Request.Context(), middleware.Owner(c).ID, in)
	}
	path := "/thinking/" + id.String()
	if status, alert, invalid := h.retry(c, err, id, &in.Version); status != 0 {
		return h.showStatus(c, status, "Edit note", "thinking", templates.NoteEditor(templates.NoteForm{Action: path, Cancel: path, In: in,
			Tags: strings.Join(in.Tags, ", "), Errors: invalid, Alert: alert}))
	}
	if err != nil {
		return err
	}
	return h.goTo(c, path, "")
}
