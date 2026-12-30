package web

import (
	"errors"
	"net/http"
	"uuid"

	"github.com/gin-gonic/gin"

	"github.com/Darlene-13/arete/internal/database/db"
	"github.com/Darlene-13/arete/internal/entity"
	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/web/views"
)

var lists = map[string]string{entity.Journal: "/journal", entity.Note: "/thinking", entity.Goal: "/goals", entity.Event: "/chronicle",
	entity.Book: "/library", entity.Path: "/learning", entity.Topic: "/learning"}

func entityPath(kind string, id uuid.UUID) string {
	switch kind {
	case entity.Event:
		return "/chronicle/events/" + id.String()
	case entity.Topic:
		return "/topics/" + id.String()
	}
	return lists[kind] + "/" + id.String()
}

func (a *App) shared(c *gin.Context, id uuid.UUID) (tags []string, linked []db.ListLinkedRow, err error) {
	ctx := c.Request.Context()
	err = all(
		func() (err error) { tags, err = a.entities.Tags(ctx, id); return err },
		func() (err error) { linked, err = a.entities.Linked(ctx, user(c).ID, id); return err },
	)
	return tags, linked, err
}

func (a *App) linkSearch(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	found, err := a.entities.Candidates(c.Request.Context(), user(c).ID, id, c.Query("q"))
	if err != nil {
		return err
	}
	results := views.LinkResults(id, c.Query("q"), found)
	if isHTMX(c) {
		a.page(c, http.StatusOK, results)
		return nil
	}
	return a.show(c, "Link", "", results)
}

func (a *App) linkChanged(c *gin.Context, id uuid.UUID) error {
	if isHTMX(c) {
		linked, err := a.entities.Linked(c.Request.Context(), user(c).ID, id)
		if err != nil {
			return err
		}
		a.page(c, http.StatusOK, views.Connections(id, linked))
		return nil
	}
	e, err := a.entities.Get(c.Request.Context(), user(c).ID, id)
	if err != nil {
		return err
	}
	return a.goTo(c, entityPath(e.Kind, id), "")
}

func (a *App) linkAdd(c *gin.Context) error {
	id, err1 := param(c, "id")
	other, err2 := uuid.Parse(c.PostForm("other"))
	if errors.Join(err1, err2) != nil {
		return fault.NotFound
	}
	if err := a.entities.Link(c.Request.Context(), user(c).ID, id, other); err != nil {
		return err
	}
	return a.linkChanged(c, id)
}

func (a *App) linkDelete(c *gin.Context) error {
	id, err1 := param(c, "id")
	other, err2 := param(c, "other")
	if err := errors.Join(err1, err2); err != nil {
		return err
	}
	if err := a.entities.Unlink(c.Request.Context(), user(c).ID, id, other); err != nil {
		return err
	}
	return a.linkChanged(c, id)
}

func (a *App) trash(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	e, err := a.entities.Get(c.Request.Context(), user(c).ID, id)
	if err != nil {
		return err
	}
	next := lists[e.Kind]
	if e.Kind == entity.Event {
		event, err := a.chronicle.Event(c.Request.Context(), user(c).ID, id)
		if err != nil {
			return err
		}
		next = dayPath(event.Day)
	}
	if err := a.entities.Trash(c.Request.Context(), user(c).ID, id); err != nil {
		return err
	}
	return a.goTo(c, next, "Moved to the trash. You can restore it from there.")
}

func (a *App) restore(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	if err := a.entities.Restore(c.Request.Context(), user(c).ID, id); err != nil {
		return err
	}
	e, err := a.entities.Get(c.Request.Context(), user(c).ID, id)
	if err != nil {
		return err
	}
	return a.goTo(c, entityPath(e.Kind, id), "Restored.")
}

func (a *App) destroy(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	if err := a.entities.Destroy(c.Request.Context(), user(c).ID, id); err != nil {
		return err
	}
	return a.goTo(c, "/trash", "Deleted for good.")
}

func (a *App) trashList(c *gin.Context) error {
	items, err := a.entities.ListTrash(c.Request.Context(), user(c).ID)
	if err != nil {
		return err
	}
	return a.show(c, "Trash", "trash", views.Trash(views.Page{User: user(c)}, items))
}

func (a *App) search(c *gin.Context) error {
	ctx, u := c.Request.Context(), user(c)
	q, tag := c.Query("q"), c.Query("tag")
	var found []db.SearchEntitiesRow
	var tagged []db.ListEntitiesByTagRow
	var err error
	if tag != "" {
		q = ""
		tagged, err = a.entities.ByTag(ctx, u.ID, tag)
	} else {
		found, err = a.entities.Search(ctx, u.ID, q)
	}
	if err != nil {
		return err
	}
	tags, err := a.entities.TagsInUse(ctx, u.ID)
	if err != nil {
		return err
	}
	return a.show(c, "Search", "search", views.Search(q, tag, found, tagged, tags))
}
