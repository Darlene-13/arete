package handlers

import (
	"slices"
	"strings"
	"uuid"

	"github.com/gin-gonic/gin"

	"github.com/Darlene-13/arete/internal/middleware"
	"github.com/Darlene-13/arete/internal/models"
	"github.com/Darlene-13/arete/internal/templates"
)

func (h *Handlers) PathListHandler(c *gin.Context) error {
	paths, err := h.learning.Paths(c.Request.Context(), middleware.Owner(c).ID, nil)
	if err != nil {
		return err
	}
	return h.show(c, "Learning Lab", "learning", templates.PathList(paths))
}

func (h *Handlers) PathNewHandler(c *gin.Context) error {
	area, cancel := "", "/learning"
	if a := c.Query("area"); slices.Contains(models.EngineeringAreas, a) {
		area, cancel = a, "/engineering/"+a
	}
	return h.show(c, "New learning path", templates.PathNav(area), templates.PathEditor(templates.PathForm{Action: "/learning", Cancel: cancel, In: models.PathInput{Area: area}}))
}

func pathInput(f *form) models.PathInput {
	return models.PathInput{Title: f.text("title"), Objectives: f.text("objectives"), Status: f.text("status"), Area: f.text("area"), Tags: models.ParseTags(f.text("tags")), Version: f.version()}
}

func (h *Handlers) PathCreateHandler(c *gin.Context) error {
	f := newForm(c)
	in := pathInput(f)
	var id uuid.UUID
	err := f.bad.Err()
	if err == nil {
		id, err = h.learning.CreatePath(c.Request.Context(), middleware.Owner(c).ID, in)
	}
	if status, alert, invalid := h.retry(c, err, id, &in.Version); status != 0 {
		return h.showStatus(c, status, "New learning path", "learning", templates.PathEditor(templates.PathForm{Action: "/learning", Cancel: "/learning", In: in,
			Tags: strings.Join(in.Tags, ", "), Errors: invalid, Alert: alert}))
	}
	if err != nil {
		return err
	}
	return h.goTo(c, "/learning/"+id.String(), "")
}

func (h *Handlers) PathReadHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	ctx, u := c.Request.Context(), middleware.Owner(c)
	d := templates.PathReadData{Today: u.Today()}
	if d.Path, err = h.learning.Path(ctx, u.ID, id); err != nil {
		return err
	}
	err = all(
		func() (err error) { d.Tags, d.Linked, err = h.shared(c, id); return err },
		func() (err error) { d.Topics, err = h.learning.Topics(ctx, u.ID, id); return err },
		func() (err error) { d.Resources, err = h.learning.Resources(ctx, u.ID, id); return err },
	)
	if err != nil {
		return err
	}
	return h.show(c, d.Path.Title, templates.PathNav(d.Path.Area), templates.PathRead(d))
}

func (h *Handlers) PathEditHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	p, err := h.learning.Path(c.Request.Context(), middleware.Owner(c).ID, id)
	if err != nil {
		return err
	}
	tags, err := h.entities.Tags(c.Request.Context(), id)
	if err != nil {
		return err
	}
	path := "/learning/" + id.String()
	return h.show(c, "Edit learning path", templates.PathNav(p.Area), templates.PathEditor(templates.PathForm{Action: path, Cancel: path, Tags: strings.Join(tags, ", "),
		In: models.PathInput{Title: p.Title, Objectives: p.Objectives, Status: p.Status, Area: p.Area, Version: p.Version}}))
}

func (h *Handlers) PathUpdateHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	f := newForm(c)
	in := pathInput(f)
	in.ID = id
	if err = f.bad.Err(); err == nil {
		err = h.learning.UpdatePath(c.Request.Context(), middleware.Owner(c).ID, in)
	}
	path := "/learning/" + id.String()
	if status, alert, invalid := h.retry(c, err, id, &in.Version); status != 0 {
		return h.showStatus(c, status, "Edit learning path", "learning", templates.PathEditor(templates.PathForm{Action: path, Cancel: path, In: in,
			Tags: strings.Join(in.Tags, ", "), Errors: invalid, Alert: alert}))
	}
	if err != nil {
		return err
	}
	return h.goTo(c, path, "")
}

func (h *Handlers) TopicAddHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	if err := h.learning.AddTopic(c.Request.Context(), middleware.Owner(c).ID, id, c.PostForm("title")); err != nil {
		return err
	}
	if area := c.PostForm("area"); slices.Contains(models.EngineeringAreas, area) {
		return h.goTo(c, "/engineering/"+area, "")
	}
	return h.goTo(c, "/learning/"+id.String(), "")
}

func (h *Handlers) ResourceAddHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	if err := h.learning.AddResource(c.Request.Context(), middleware.Owner(c).ID, id, c.PostForm("title"), c.PostForm("url")); err != nil {
		return err
	}
	return h.goTo(c, "/learning/"+id.String(), "")
}

func (h *Handlers) ResourceToggleHandler(c *gin.Context) error {
	return h.onOwner(c, "/learning/", func(id uuid.UUID) (uuid.UUID, error) {
		return h.learning.ToggleResource(c.Request.Context(), middleware.Owner(c).ID, id)
	})
}

func (h *Handlers) ResourceDeleteHandler(c *gin.Context) error {
	return h.onOwner(c, "/learning/", func(id uuid.UUID) (uuid.UUID, error) {
		return h.learning.DeleteResource(c.Request.Context(), middleware.Owner(c).ID, id)
	})
}

func (h *Handlers) TopicReadHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	ctx, u := c.Request.Context(), middleware.Owner(c)
	d := templates.TopicData{Today: u.Today()}
	if d.Topic, err = h.learning.Topic(ctx, u.ID, id); err != nil {
		return err
	}
	err = all(
		func() (err error) { d.Levels, err = h.learning.LevelHistory(ctx, u.ID, id); return err },
		func() (err error) { d.Sessions, err = h.learning.StudySessions(ctx, u.ID, id); return err },
		func() (err error) { d.Notes, err = h.notes.About(ctx, u.ID, id); return err },
		func() (err error) { d.Linked, err = h.entities.Linked(ctx, u.ID, id); return err },
	)
	if err != nil {
		return err
	}
	return h.show(c, d.Topic.Title, templates.PathNav(d.Topic.Area), templates.TopicRead(d))
}

func (h *Handlers) onTopic(c *gin.Context, read func(id uuid.UUID, f *form) (change func() error)) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	f := newForm(c)
	change := read(id, f)
	if err := f.bad.Err(); err != nil {
		return err
	}
	if err := change(); err != nil {
		return err
	}
	return h.goTo(c, "/topics/"+id.String(), "")
}

func (h *Handlers) TopicRenameHandler(c *gin.Context) error {
	return h.onTopic(c, func(id uuid.UUID, f *form) func() error {
		title, version := f.text("title"), f.version()
		return func() error {
			return h.learning.RenameTopic(c.Request.Context(), middleware.Owner(c).ID, id, title, version)
		}
	})
}

func (h *Handlers) TopicLevelHandler(c *gin.Context) error {
	return h.onTopic(c, func(id uuid.UUID, f *form) func() error {
		level, day := f.integer("level"), f.mustDay("day")
		return func() error {
			return h.learning.RecordLevel(c.Request.Context(), middleware.Owner(c), id, level, f.text("evidence"), f.text("link"), day)
		}
	})
}

func (h *Handlers) TopicStudyHandler(c *gin.Context) error {
	return h.onTopic(c, func(id uuid.UUID, f *form) func() error {
		day, minutes := f.mustDay("day"), f.integer("minutes")
		return func() error {
			return h.learning.LogStudy(c.Request.Context(), middleware.Owner(c), id, day, minutes, f.text("activity"), f.text("notes"))
		}
	})
}

func (h *Handlers) TopicReviewHandler(c *gin.Context) error {
	return h.onTopic(c, func(id uuid.UUID, f *form) func() error {
		day := f.day("day")
		return func() error { return h.learning.SetReview(c.Request.Context(), middleware.Owner(c).ID, id, day) }
	})
}

func (h *Handlers) TopicLevelDeleteHandler(c *gin.Context) error {
	return h.onOwner(c, "/topics/", func(id uuid.UUID) (uuid.UUID, error) {
		return h.learning.DeleteLevel(c.Request.Context(), middleware.Owner(c).ID, id)
	})
}

func (h *Handlers) StudyDeleteHandler(c *gin.Context) error {
	return h.onOwner(c, "/topics/", func(id uuid.UUID) (uuid.UUID, error) {
		return h.learning.DeleteStudy(c.Request.Context(), middleware.Owner(c).ID, id)
	})
}
