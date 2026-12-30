package handlers

import (
	"errors"
	"net/http"
	"uuid"

	"github.com/gin-gonic/gin"

	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/middleware"
	"github.com/Darlene-13/arete/internal/models"
	"github.com/Darlene-13/arete/internal/postgres/db"
	"github.com/Darlene-13/arete/internal/templates"
)

var lists = map[string]string{models.KindJournal: "/journal", models.KindNote: "/thinking", models.KindGoal: "/goals", models.KindEvent: "/chronicle",
	models.KindBook: "/library", models.KindPath: "/learning", models.KindTopic: "/learning"}

func listPath(kind string) string {
	if s, ok := models.SectionByKind(kind); ok {
		return "/global/" + s.Slug
	}
	return lists[kind]
}

func entityPath(kind string, id uuid.UUID) string {
	switch kind {
	case models.KindEvent:
		return "/chronicle/events/" + id.String()
	case models.KindTopic:
		return "/topics/" + id.String()
	}
	return listPath(kind) + "/" + id.String()
}

func (h *Handlers) shared(c *gin.Context, id uuid.UUID) (tags []string, linked []db.ListLinkedRow, err error) {
	ctx := c.Request.Context()
	err = all(
		func() (err error) { tags, err = h.entities.Tags(ctx, id); return err },
		func() (err error) { linked, err = h.entities.Linked(ctx, middleware.Owner(c).ID, id); return err },
	)
	return tags, linked, err
}

func (h *Handlers) LinkSearchHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	found, err := h.entities.Candidates(c.Request.Context(), middleware.Owner(c).ID, id, c.Query("q"))
	if err != nil {
		return err
	}
	results := templates.LinkResults(id, c.Query("q"), found)
	if isHTMX(c) {
		h.page(c, http.StatusOK, results)
		return nil
	}
	return h.show(c, "Link", "", results)
}

func (h *Handlers) linkChanged(c *gin.Context, id uuid.UUID) error {
	if isHTMX(c) {
		linked, err := h.entities.Linked(c.Request.Context(), middleware.Owner(c).ID, id)
		if err != nil {
			return err
		}
		h.page(c, http.StatusOK, templates.Connections(id, linked))
		return nil
	}
	e, err := h.entities.Get(c.Request.Context(), middleware.Owner(c).ID, id)
	if err != nil {
		return err
	}
	return h.goTo(c, entityPath(e.Kind, id), "")
}

func (h *Handlers) LinkAddHandler(c *gin.Context) error {
	id, err1 := param(c, "id")
	other, err2 := uuid.Parse(c.PostForm("other"))
	if errors.Join(err1, err2) != nil {
		return fault.ErrNotFound
	}
	if err := h.entities.Link(c.Request.Context(), middleware.Owner(c).ID, id, other); err != nil {
		return err
	}
	return h.linkChanged(c, id)
}

func (h *Handlers) LinkDeleteHandler(c *gin.Context) error {
	id, err1 := param(c, "id")
	other, err2 := param(c, "other")
	if err := errors.Join(err1, err2); err != nil {
		return err
	}
	if err := h.entities.Unlink(c.Request.Context(), middleware.Owner(c).ID, id, other); err != nil {
		return err
	}
	return h.linkChanged(c, id)
}

func (h *Handlers) TrashHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	e, err := h.entities.Get(c.Request.Context(), middleware.Owner(c).ID, id)
	if err != nil {
		return err
	}
	next := listPath(e.Kind)
	if e.Kind == models.KindEvent {
		event, err := h.chronicle.Event(c.Request.Context(), middleware.Owner(c).ID, id)
		if err != nil {
			return err
		}
		next = dayPath(event.Day)
	}
	if err := h.entities.Trash(c.Request.Context(), middleware.Owner(c).ID, id); err != nil {
		return err
	}
	return h.goTo(c, next, "Moved to the trash. You can restore it from there.")
}

func (h *Handlers) RestoreHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	if err := h.entities.Restore(c.Request.Context(), middleware.Owner(c).ID, id); err != nil {
		return err
	}
	e, err := h.entities.Get(c.Request.Context(), middleware.Owner(c).ID, id)
	if err != nil {
		return err
	}
	return h.goTo(c, entityPath(e.Kind, id), "Restored.")
}

func (h *Handlers) DestroyHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	if err := h.entities.Destroy(c.Request.Context(), middleware.Owner(c).ID, id); err != nil {
		return err
	}
	return h.goTo(c, "/trash", "Deleted for good.")
}

func (h *Handlers) TrashListHandler(c *gin.Context) error {
	items, err := h.entities.ListTrash(c.Request.Context(), middleware.Owner(c).ID)
	if err != nil {
		return err
	}
	return h.show(c, "Trash", "trash", templates.Trash(templates.Page{User: middleware.Owner(c)}, items))
}

func (h *Handlers) SearchHandler(c *gin.Context) error {
	ctx, u := c.Request.Context(), middleware.Owner(c)
	q, tag := c.Query("q"), c.Query("tag")
	var found []db.SearchEntitiesRow
	var tagged []db.ListEntitiesByTagRow
	var err error
	if tag != "" {
		q = ""
		tagged, err = h.entities.ByTag(ctx, u.ID, tag)
	} else {
		found, err = h.entities.Search(ctx, u.ID, q)
	}
	if err != nil {
		return err
	}
	tags, err := h.entities.TagsInUse(ctx, u.ID)
	if err != nil {
		return err
	}
	return h.show(c, "Search", "search", templates.Search(q, tag, found, tagged, tags))
}
