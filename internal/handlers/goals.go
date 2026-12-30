package handlers

import (
	"strings"
	"uuid"

	"github.com/gin-gonic/gin"

	"github.com/Darlene-13/arete/internal/middleware"
	"github.com/Darlene-13/arete/internal/models"
	"github.com/Darlene-13/arete/internal/templates"
)

func (h *Handlers) GoalListHandler(c *gin.Context) error {
	list, err := h.goals.List(c.Request.Context(), middleware.Owner(c).ID, nil)
	if err != nil {
		return err
	}
	return h.show(c, "Goals", "goals", templates.GoalList(middleware.Owner(c).Today(), list))
}

func (h *Handlers) GoalNewHandler(c *gin.Context) error {
	return h.show(c, "New goal", "goals", templates.GoalEditor(templates.GoalForm{Action: "/goals", Cancel: "/goals"}))
}

func goalInput(f *form) models.GoalInput {
	return models.GoalInput{Title: f.text("title"), Description: f.text("description"), Status: f.text("status"), Target: f.day("target"),
		Tags: models.ParseTags(f.text("tags")), Version: f.version()}
}

func (h *Handlers) GoalCreateHandler(c *gin.Context) error {
	f := newForm(c)
	in := goalInput(f)
	id := uuid.UUID{}
	err := f.bad.Err()
	if err == nil {
		id, err = h.goals.Create(c.Request.Context(), middleware.Owner(c).ID, in)
	}
	if status, alert, invalid := h.retry(c, err, id, &in.Version); status != 0 {
		return h.showStatus(c, status, "New goal", "goals", templates.GoalEditor(templates.GoalForm{Action: "/goals", Cancel: "/goals", In: in,
			Tags: strings.Join(in.Tags, ", "), Errors: invalid, Alert: alert}))
	}
	if err != nil {
		return err
	}
	return h.goTo(c, "/goals/"+id.String(), "")
}

func (h *Handlers) GoalReadHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	ctx, u := c.Request.Context(), middleware.Owner(c)
	d := templates.GoalReadData{Today: u.Today()}
	if d.Goal, err = h.goals.Get(ctx, u.ID, id); err != nil {
		return err
	}
	err = all(
		func() (err error) { d.Tags, d.Linked, err = h.shared(c, id); return err },
		func() (err error) { d.Milestones, err = h.goals.Milestones(ctx, u.ID, id); return err },
		func() error { rows, err := h.goals.OpenTasks(ctx, u.ID, &id); d.Open = rows; return err },
		func() error {
			rows, err := h.goals.DoneTasks(ctx, u.ID, &id)
			for _, r := range rows {
				d.Done = append(d.Done, templates.Task(r))
			}
			return err
		},
	)
	if err != nil {
		return err
	}
	return h.show(c, d.Goal.Title, "goals", templates.GoalRead(d))
}

func (h *Handlers) GoalEditHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	g, err := h.goals.Get(c.Request.Context(), middleware.Owner(c).ID, id)
	if err != nil {
		return err
	}
	tags, err := h.entities.Tags(c.Request.Context(), id)
	if err != nil {
		return err
	}
	path := "/goals/" + id.String()
	return h.show(c, "Edit goal", "goals", templates.GoalEditor(templates.GoalForm{Action: path, Cancel: path, Tags: strings.Join(tags, ", "),
		In: models.GoalInput{Title: g.Title, Description: g.Description, Status: g.Status, Target: g.TargetDay, Version: g.Version}}))
}

func (h *Handlers) GoalUpdateHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	f := newForm(c)
	in := goalInput(f)
	in.ID = id
	if err = f.bad.Err(); err == nil {
		err = h.goals.Update(c.Request.Context(), middleware.Owner(c).ID, in)
	}
	path := "/goals/" + id.String()
	if status, alert, invalid := h.retry(c, err, id, &in.Version); status != 0 {
		return h.showStatus(c, status, "Edit goal", "goals", templates.GoalEditor(templates.GoalForm{Action: path, Cancel: path, In: in,
			Tags: strings.Join(in.Tags, ", "), Errors: invalid, Alert: alert}))
	}
	if err != nil {
		return err
	}
	return h.goTo(c, path, "")
}

func (h *Handlers) MilestoneAddHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	f := newForm(c)
	due := f.day("due")
	if err := f.bad.Err(); err != nil {
		return err
	}
	if err := h.goals.AddMilestone(c.Request.Context(), middleware.Owner(c).ID, id, f.text("title"), due); err != nil {
		return err
	}
	return h.goTo(c, "/goals/"+id.String(), "")
}

func (h *Handlers) onOwner(c *gin.Context, base string, fn func(id uuid.UUID) (uuid.UUID, error)) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	parent, err := fn(id)
	if err != nil {
		return err
	}
	return h.done(c, base+parent.String())
}

func (h *Handlers) MilestoneToggleHandler(c *gin.Context) error {
	return h.onOwner(c, "/goals/", func(id uuid.UUID) (uuid.UUID, error) {
		return h.goals.ToggleMilestone(c.Request.Context(), middleware.Owner(c).ID, id)
	})
}

func (h *Handlers) MilestoneDeleteHandler(c *gin.Context) error {
	return h.onOwner(c, "/goals/", func(id uuid.UUID) (uuid.UUID, error) {
		return h.goals.DeleteMilestone(c.Request.Context(), middleware.Owner(c).ID, id)
	})
}
