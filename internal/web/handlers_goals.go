package web

import (
	"net/http"
	"strings"
	"time"
	"uuid"

	"github.com/gin-gonic/gin"

	"github.com/Darlene-13/arete/internal/entity"
	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/goals"
	"github.com/Darlene-13/arete/internal/web/views"
)

func (a *App) goalList(c *gin.Context) error {
	list, err := a.goals.List(c.Request.Context(), user(c).ID, nil)
	if err != nil {
		return err
	}
	return a.show(c, "Goals", "goals", views.GoalList(user(c).Today(), list))
}

func (a *App) goalNew(c *gin.Context) error {
	return a.show(c, "New goal", "goals", views.GoalEditor(views.GoalForm{Action: "/goals", Cancel: "/goals"}))
}

func goalInput(f *form) goals.Input {
	return goals.Input{Title: f.text("title"), Description: f.text("description"), Status: f.text("status"), Target: f.day("target"),
		Tags: entity.ParseTags(f.text("tags")), Version: f.version()}
}

func (a *App) goalCreate(c *gin.Context) error {
	f := newForm(c)
	in := goalInput(f)
	id := uuid.UUID{}
	err := f.bad.Err()
	if err == nil {
		id, err = a.goals.Create(c.Request.Context(), user(c).ID, in)
	}
	if status, alert, invalid := a.retry(c, err, id, &in.Version); status != 0 {
		return a.showStatus(c, status, "New goal", "goals", views.GoalEditor(views.GoalForm{Action: "/goals", Cancel: "/goals", In: in,
			Tags: strings.Join(in.Tags, ", "), Errors: invalid, Alert: alert}))
	}
	if err != nil {
		return err
	}
	return a.goTo(c, "/goals/"+id.String(), "")
}

func (a *App) goalRead(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	ctx, u := c.Request.Context(), user(c)
	d := views.GoalReadData{Today: u.Today()}
	if d.Goal, err = a.goals.Get(ctx, u.ID, id); err != nil {
		return err
	}
	err = all(
		func() (err error) { d.Tags, d.Linked, err = a.shared(c, id); return err },
		func() (err error) { d.Milestones, err = a.goals.Milestones(ctx, u.ID, id); return err },
		func() error { rows, err := a.goals.OpenTasks(ctx, u.ID, &id); d.Open = rows; return err },
		func() error {
			rows, err := a.goals.DoneTasks(ctx, u.ID, &id)
			for _, r := range rows {
				d.Done = append(d.Done, views.Task(r))
			}
			return err
		},
	)
	if err != nil {
		return err
	}
	return a.show(c, d.Goal.Title, "goals", views.GoalRead(d))
}

func (a *App) goalEdit(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	g, err := a.goals.Get(c.Request.Context(), user(c).ID, id)
	if err != nil {
		return err
	}
	tags, err := a.entities.Tags(c.Request.Context(), id)
	if err != nil {
		return err
	}
	path := "/goals/" + id.String()
	return a.show(c, "Edit goal", "goals", views.GoalEditor(views.GoalForm{Action: path, Cancel: path, Tags: strings.Join(tags, ", "),
		In: goals.Input{Title: g.Title, Description: g.Description, Status: g.Status, Target: g.TargetDay, Version: g.Version}}))
}

func (a *App) goalUpdate(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	f := newForm(c)
	in := goalInput(f)
	in.ID = id
	if err = f.bad.Err(); err == nil {
		err = a.goals.Update(c.Request.Context(), user(c).ID, in)
	}
	path := "/goals/" + id.String()
	if status, alert, invalid := a.retry(c, err, id, &in.Version); status != 0 {
		return a.showStatus(c, status, "Edit goal", "goals", views.GoalEditor(views.GoalForm{Action: path, Cancel: path, In: in,
			Tags: strings.Join(in.Tags, ", "), Errors: invalid, Alert: alert}))
	}
	if err != nil {
		return err
	}
	return a.goTo(c, path, "")
}

func (a *App) milestoneAdd(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	f := newForm(c)
	due := f.day("due")
	if err := f.bad.Err(); err != nil {
		return err
	}
	if err := a.goals.AddMilestone(c.Request.Context(), user(c).ID, id, f.text("title"), due); err != nil {
		return err
	}
	return a.goTo(c, "/goals/"+id.String(), "")
}

func (a *App) onOwner(c *gin.Context, base string, fn func(id uuid.UUID) (uuid.UUID, error)) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	parent, err := fn(id)
	if err != nil {
		return err
	}
	return a.done(c, base+parent.String())
}

func (a *App) milestoneToggle(c *gin.Context) error {
	return a.onOwner(c, "/goals/", func(id uuid.UUID) (uuid.UUID, error) {
		return a.goals.ToggleMilestone(c.Request.Context(), user(c).ID, id)
	})
}

func (a *App) milestoneDelete(c *gin.Context) error {
	return a.onOwner(c, "/goals/", func(id uuid.UUID) (uuid.UUID, error) {
		return a.goals.DeleteMilestone(c.Request.Context(), user(c).ID, id)
	})
}

func (a *App) taskList(c *gin.Context) error {
	ctx, u := c.Request.Context(), user(c)
	open, err := a.goals.OpenTasks(ctx, u.ID, nil)
	if err != nil {
		return err
	}
	rows, err := a.goals.DoneTasks(ctx, u.ID, nil)
	if err != nil {
		return err
	}
	done := make([]views.Task, len(rows))
	for i, r := range rows {
		done[i] = views.Task(r)
	}
	active, err := a.activeGoals(ctx, c)
	if err != nil {
		return err
	}
	return a.show(c, "Tasks", "goals", views.TaskList(u.Today(), open, done, active))
}

func taskInput(f *form) goals.TaskInput {
	return goals.TaskInput{Title: f.text("title"), Due: f.day("due"), GoalID: f.id("goal_id")}
}

func (a *App) taskAdd(c *gin.Context) error {
	f := newForm(c)
	in := taskInput(f)
	if err := f.bad.Err(); err != nil {
		return err
	}
	if f.text("today") == "1" {
		today := user(c).Today()
		in.Priority = &today
	}
	if err := a.goals.AddTask(c.Request.Context(), user(c).ID, in); err != nil {
		return err
	}
	return a.done(c, "/tasks")
}

func (a *App) taskEdit(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	t, err := a.goals.Task(c.Request.Context(), user(c).ID, id)
	if err != nil {
		return err
	}
	list, err := a.goals.List(c.Request.Context(), user(c).ID, nil)
	if err != nil {
		return err
	}
	return a.show(c, "Edit task", "goals", views.TaskEditor(t, list))
}

func (a *App) taskUpdate(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	f := newForm(c)
	in := taskInput(f)
	if err := f.bad.Err(); err != nil {
		return err
	}
	if err := a.goals.UpdateTask(c.Request.Context(), user(c).ID, id, in); err != nil {
		return err
	}
	return a.goTo(c, "/tasks", "Task saved.")
}

func (a *App) taskDone(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	if err := a.goals.SetTaskDone(c.Request.Context(), user(c).ID, id, c.PostForm("done") == "1"); err != nil {
		return err
	}
	return a.done(c, "/tasks")
}

func (a *App) taskToday(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	var day *time.Time
	if c.PostForm("today") == "1" {
		today := user(c).Today()
		day = &today
	}
	if err := a.goals.SetTaskPriority(c.Request.Context(), user(c).ID, id, day); err != nil {
		return err
	}
	return a.done(c, "/tasks")
}

func (a *App) taskDelete(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	if err := a.goals.DeleteTask(c.Request.Context(), user(c).ID, id); err != nil {
		return err
	}
	return a.goTo(c, "/tasks", "Task deleted.")
}

func (a *App) habitList(c *gin.Context) error {
	days, list, err := a.habitWindow(c)
	if err != nil {
		return err
	}
	active, err := a.activeGoals(c.Request.Context(), c)
	if err != nil {
		return err
	}
	return a.show(c, "Habits", "goals", views.HabitList(days, list, active))
}

func (a *App) habitAdd(c *gin.Context) error {
	f := newForm(c)
	goalID := f.id("goal_id")
	if err := f.bad.Err(); err != nil {
		return err
	}
	if err := a.goals.AddHabit(c.Request.Context(), user(c), f.text("name"), goalID); err != nil {
		return err
	}
	return a.goTo(c, "/habits", "")
}

func (a *App) habitRename(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	if err := a.goals.RenameHabit(c.Request.Context(), user(c).ID, id, c.PostForm("name")); err != nil {
		return err
	}
	return a.goTo(c, "/habits", "")
}

func (a *App) habitMark(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	f := newForm(c)
	day := f.mustDay("day")
	if err := f.bad.Err(); err != nil {
		return err
	}
	if day.IsZero() {
		return fault.Invalid{"day": "Choose a date."}
	}
	if err := a.goals.MarkHabit(c.Request.Context(), user(c), id, day, c.PostForm("done") == "1"); err != nil {
		return err
	}
	return a.done(c, "/habits")
}

func (a *App) habitArchive(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	if err := a.goals.ArchiveHabit(c.Request.Context(), user(c).ID, id, c.PostForm("archived") == "1"); err != nil {
		return err
	}
	return a.goTo(c, "/habits", "")
}

func (a *App) habitDelete(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	if err := a.goals.DeleteHabit(c.Request.Context(), user(c).ID, id); err != nil {
		return err
	}
	c.Redirect(http.StatusSeeOther, "/habits")
	return nil
}
