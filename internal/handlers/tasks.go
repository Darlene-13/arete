package handlers

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Darlene-13/arete/internal/middleware"
	"github.com/Darlene-13/arete/internal/models"
	"github.com/Darlene-13/arete/internal/templates"
)

func (h *Handlers) TaskListHandler(c *gin.Context) error {
	ctx, u := c.Request.Context(), middleware.Owner(c)
	open, err := h.goals.OpenTasks(ctx, u.ID, nil)
	if err != nil {
		return err
	}
	rows, err := h.goals.DoneTasks(ctx, u.ID, nil)
	if err != nil {
		return err
	}
	done := make([]templates.Task, len(rows))
	for i, r := range rows {
		done[i] = templates.Task(r)
	}
	active, err := h.activeGoals(ctx, c)
	if err != nil {
		return err
	}
	return h.show(c, "Tasks", "goals", templates.TaskList(u.Today(), open, done, active))
}

func taskInput(f *form) models.TaskInput {
	return models.TaskInput{Title: f.text("title"), Due: f.day("due"), GoalID: f.id("goal_id")}
}

func (h *Handlers) TaskAddHandler(c *gin.Context) error {
	f := newForm(c)
	in := taskInput(f)
	if err := f.bad.Err(); err != nil {
		return err
	}
	if f.text("today") == "1" {
		today := middleware.Owner(c).Today()
		in.Priority = &today
	}
	if err := h.goals.AddTask(c.Request.Context(), middleware.Owner(c).ID, in); err != nil {
		return err
	}
	return h.done(c, "/tasks")
}

func (h *Handlers) TaskEditHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	t, err := h.goals.Task(c.Request.Context(), middleware.Owner(c).ID, id)
	if err != nil {
		return err
	}
	list, err := h.goals.List(c.Request.Context(), middleware.Owner(c).ID, nil)
	if err != nil {
		return err
	}
	return h.show(c, "Edit task", "goals", templates.TaskEditor(t, list))
}

func (h *Handlers) TaskUpdateHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	f := newForm(c)
	in := taskInput(f)
	if err := f.bad.Err(); err != nil {
		return err
	}
	if err := h.goals.UpdateTask(c.Request.Context(), middleware.Owner(c).ID, id, in); err != nil {
		return err
	}
	return h.goTo(c, "/tasks", "Task saved.")
}

func (h *Handlers) TaskDoneHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	if err := h.goals.SetTaskDone(c.Request.Context(), middleware.Owner(c).ID, id, c.PostForm("done") == "1"); err != nil {
		return err
	}
	return h.done(c, "/tasks")
}

func (h *Handlers) TaskTodayHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	var day *time.Time
	if c.PostForm("today") == "1" {
		today := middleware.Owner(c).Today()
		day = &today
	}
	if err := h.goals.SetTaskPriority(c.Request.Context(), middleware.Owner(c).ID, id, day); err != nil {
		return err
	}
	return h.done(c, "/tasks")
}

func (h *Handlers) TaskDeleteHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	if err := h.goals.DeleteTask(c.Request.Context(), middleware.Owner(c).ID, id); err != nil {
		return err
	}
	return h.goTo(c, "/tasks", "Task deleted.")
}
