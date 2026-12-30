package handlers

import (
	"net/url"
	"slices"
	"strings"
	"time"
	"uuid"

	"github.com/gin-gonic/gin"

	"github.com/Darlene-13/arete/internal/middleware"
	"github.com/Darlene-13/arete/internal/models"
	"github.com/Darlene-13/arete/internal/templates"
)

func (h *Handlers) TaskListHandler(c *gin.Context) error {
	ctx, u := c.Request.Context(), middleware.Owner(c)
	d := templates.TaskPage{Today: u.Today(), User: u, View: c.DefaultQuery("view", "today"), Search: c.Query("q"), Page: pageNumber(c)}
	if !slices.Contains(templates.TaskViews, d.View) {
		d.View = "today"
	}
	var category *uuid.UUID
	if id, err := uuid.Parse(c.Query("category")); err == nil {
		category, d.Category = &id, id.String()
	}
	start, _ := u.Bounds(d.Today)
	err := all(
		func() (err error) { d.Categories, err = h.goals.TaskCategories(ctx, u.ID); return err },
		func() (err error) { d.Goals, err = h.activeGoals(ctx, c); return err },
		func() error {
			open, err := h.goals.OpenTasks(ctx, u.ID, nil, category)
			d.Plan = models.PlanTasks(open, d.Today)
			return err
		},
		func() (err error) {
			if d.View == "done" {
				d.Done, d.More, err = h.goals.DoneTasks(ctx, u.ID, models.DoneFilter{CategoryID: category, Search: query(c, "q"), Page: d.Page})
			} else {
				d.Done, _, err = h.goals.DoneTasks(ctx, u.ID, models.DoneFilter{CategoryID: category, Since: &start})
			}
			return err
		},
	)
	if err != nil {
		return err
	}
	return h.show(c, "To-do", "tasks", templates.TaskList(d))
}

func taskInput(f *form) models.TaskInput {
	return models.TaskInput{Title: f.text("title"), Notes: f.text("notes"), Due: f.day("due"), Minute: f.clock("time"), GoalID: f.id("goal_id"),
		CategoryID: f.id("category_id"), Repeats: f.text("repeats"), Starred: f.text("starred") == "1"}
}

func withQuick(in models.TaskInput, today time.Time) models.TaskInput {
	q := models.ParseQuickTask(in.Title, today)
	in.Title, in.Category, in.Starred = q.Title, q.Category, in.Starred || q.Starred
	if in.Due == nil {
		in.Due = q.Due
	}
	if in.Minute == nil {
		in.Minute = q.Minute
	}
	if in.Repeats == "" {
		in.Repeats = q.Repeats
	}
	return in
}

func (h *Handlers) TaskAddHandler(c *gin.Context) error {
	f, u := newForm(c), middleware.Owner(c)
	in := taskInput(f)
	if err := f.bad.Err(); err != nil {
		return err
	}
	today := u.Today()
	if f.text("quick") == "1" {
		in = withQuick(in, today)
	}
	if f.text("today") == "1" && in.Due == nil {
		in.Priority = &today
	}
	saved, err := h.goals.AddTask(c.Request.Context(), u, in)
	if err != nil {
		return err
	}
	if f.text("quick") == "1" {
		if notice := templates.TaskAdded(saved, today); isHTMX(c) {
			c.Header("X-Notice", url.PathEscape(notice))
		} else {
			h.flash(c, notice, "")
		}
	}
	return h.done(c, "/tasks")
}

func (h *Handlers) TaskEditHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	ctx, u := c.Request.Context(), middleware.Owner(c)
	d := templates.TaskForm{ID: id, Back: localPath(back(c, "/tasks"), "/tasks")}
	t, err := h.goals.Task(ctx, u.ID, id)
	if err != nil {
		return err
	}
	d.In = models.TaskInput{Title: t.Title, Notes: t.Notes, Due: t.DueDay, Minute: t.AtMinute, GoalID: t.GoalID, CategoryID: t.CategoryID, Repeats: t.Repeats, Starred: t.Starred}
	return h.taskEditor(c, 200, d)
}

func (h *Handlers) taskEditor(c *gin.Context, status int, d templates.TaskForm) error {
	ctx, u := c.Request.Context(), middleware.Owner(c)
	err := all(
		func() (err error) { d.Categories, err = h.goals.TaskCategories(ctx, u.ID); return err },
		func() (err error) { d.Goals, err = h.goals.List(ctx, u.ID, nil); return err },
	)
	if err != nil {
		return err
	}
	return h.showStatus(c, status, "Edit task", "tasks", templates.TaskEditor(d))
}

func (h *Handlers) TaskUpdateHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	f := newForm(c)
	in := taskInput(f)
	to := localPath(f.text("back"), "/tasks")
	if err = f.bad.Err(); err == nil {
		err = h.goals.UpdateTask(c.Request.Context(), middleware.Owner(c), id, in)
	}
	var version int32
	if status, alert, invalid := h.retry(c, err, id, &version); status != 0 {
		return h.taskEditor(c, status, templates.TaskForm{ID: id, Back: to, In: in, Errors: invalid, Alert: alert})
	}
	if err != nil {
		return err
	}
	return h.goTo(c, to, "Task saved.")
}

func (h *Handlers) TaskDoneHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	ctx, u, notice := c.Request.Context(), middleware.Owner(c), "Back on your list."
	if c.PostForm("done") == "1" {
		next, err := h.goals.FinishTask(ctx, u, id)
		if err != nil {
			return err
		}
		notice = templates.TaskFinished(next, u.Today())
	} else if err := h.goals.ReopenTask(ctx, u.ID, id); err != nil {
		return err
	}
	if isHTMX(c) {
		c.Header("X-Notice", url.PathEscape(notice))
	} else {
		h.flash(c, notice, "")
	}
	return h.done(c, "/tasks")
}

func (h *Handlers) onTask(c *gin.Context, fn func(u models.Owner, id uuid.UUID) error) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	if err := fn(middleware.Owner(c), id); err != nil {
		return err
	}
	return h.done(c, "/tasks")
}

func (h *Handlers) TaskTodayHandler(c *gin.Context) error {
	return h.onTask(c, func(u models.Owner, id uuid.UUID) error {
		var day *time.Time
		if c.PostForm("today") == "1" {
			today := u.Today()
			day = &today
		}
		return h.goals.SetTaskPriority(c.Request.Context(), u.ID, id, day)
	})
}

func (h *Handlers) TaskTomorrowHandler(c *gin.Context) error {
	return h.onTask(c, func(u models.Owner, id uuid.UUID) error {
		return h.goals.MoveTask(c.Request.Context(), u.ID, id, u.Today().AddDate(0, 0, 1))
	})
}

func (h *Handlers) TaskStarHandler(c *gin.Context) error {
	return h.onTask(c, func(u models.Owner, id uuid.UUID) error { return h.goals.StarTask(c.Request.Context(), u.ID, id) })
}

func (h *Handlers) TaskOverdueHandler(c *gin.Context) error {
	if _, err := h.goals.MoveOverdue(c.Request.Context(), middleware.Owner(c)); err != nil {
		return err
	}
	return h.goTo(c, "/tasks", "Moved to today.")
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

func (h *Handlers) TaskCategoriesHandler(c *gin.Context) error {
	list, err := h.goals.TaskCategories(c.Request.Context(), middleware.Owner(c).ID)
	if err != nil {
		return err
	}
	return h.show(c, "To-do categories", "tasks", templates.TaskCategoryList(list))
}

func (h *Handlers) TaskCategoryAddHandler(c *gin.Context) error {
	if err := h.goals.AddTaskCategory(c.Request.Context(), middleware.Owner(c).ID, c.PostForm("name")); err != nil {
		return err
	}
	return h.goTo(c, "/tasks/categories", "")
}

func (h *Handlers) TaskCategoryUpdateHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	f := newForm(c)
	colour := f.integer("colour")
	if err := f.bad.Err(); err != nil {
		return err
	}
	if err := h.goals.UpdateTaskCategory(c.Request.Context(), middleware.Owner(c).ID, id, strings.TrimSpace(f.text("name")), colour); err != nil {
		return err
	}
	return h.goTo(c, "/tasks/categories", "Category saved.")
}

func (h *Handlers) TaskCategoryDeleteHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	if err := h.goals.DeleteTaskCategory(c.Request.Context(), middleware.Owner(c).ID, id); err != nil {
		return err
	}
	return h.goTo(c, "/tasks/categories", "Category deleted. Its tasks are still on your list.")
}
