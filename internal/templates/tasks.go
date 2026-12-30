package templates

import (
	"fmt"
	"net/url"
	"strings"
	"time"
	"uuid"

	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/models"
	"github.com/Darlene-13/arete/internal/postgres/db"
)

type Task = models.Task

var TaskViews = []string{"today", "upcoming", "anytime", "done"}

var categoryColours = []string{"Chocolate", "Bronze", "Olive", "Forest", "Clay", "Sand"}

var repeatNames = map[string]string{"": "Doesn’t repeat", "daily": "Every day", "weekdays": "Every weekday", "weekly": "Every week", "monthly": "Every month"}

type TaskPage struct {
	Today      time.Time
	User       models.Owner
	View       string
	Category   string
	Search     string
	Page       int
	More       bool
	Plan       models.TaskPlan
	Done       []Task
	Categories []db.ListTaskCategoriesRow
	Goals      []db.ListGoalsRow
}

type TaskForm struct {
	ID         uuid.UUID
	Back       string
	In         models.TaskInput
	Categories []db.ListTaskCategoriesRow
	Goals      []db.ListGoalsRow
	Errors     fault.Invalid
	Alert      string
}

func (d TaskPage) href(view, category string) string {
	q := url.Values{"view": {view}}
	if category != "" {
		q.Set("category", category)
	}
	return "/tasks?" + q.Encode()
}

func (d TaskPage) pageBase() string {
	q := url.Values{"view": {"done"}}
	if d.Category != "" {
		q.Set("category", d.Category)
	}
	if d.Search != "" {
		q.Set("q", d.Search)
	}
	return "/tasks?" + q.Encode() + "&"
}

func (d TaskPage) count(view string) int {
	switch view {
	case "today":
		return len(d.Plan.Overdue) + len(d.Plan.Today)
	case "upcoming":
		return len(d.Plan.Upcoming)
	case "anytime":
		return len(d.Plan.Anytime)
	}
	return 0
}

type taskDay struct {
	Day   time.Time
	Tasks []Task
}

func byDue(tasks []Task) (out []taskDay) {
	for _, t := range tasks {
		if n := len(out); n == 0 || !out[n-1].Day.Equal(*t.DueDay) {
			out = append(out, taskDay{Day: *t.DueDay})
		}
		out[len(out)-1].Tasks = append(out[len(out)-1].Tasks, t)
	}
	return out
}

func byFinished(tasks []Task, u models.Owner) (out []taskDay) {
	for _, t := range tasks {
		day := u.DayOf(*t.CompletedAt)
		if n := len(out); n == 0 || !out[n-1].Day.Equal(day) {
			out = append(out, taskDay{Day: day})
		}
		out[len(out)-1].Tasks = append(out[len(out)-1].Tasks, t)
	}
	return out
}

func minuteClock(m *int16) string {
	if m == nil {
		return ""
	}
	return fmt.Sprintf("%02d:%02d", *m/60, *m%60)
}

func dotClass(colour *int16) string {
	if colour == nil {
		return "cat-dot"
	}
	return "cat-dot cat-" + num(int(*colour))
}

func dueText(t Task, today time.Time) string {
	if t.DueDay == nil {
		return ""
	}
	day := capitalised(relDay(*t.DueDay, today))
	if t.AtMinute == nil {
		return day
	}
	if t.DueDay.Equal(today) {
		return minuteClock(t.AtMinute)
	}
	return day + ", " + minuteClock(t.AtMinute)
}

func TaskAdded(in models.TaskInput, today time.Time) string {
	if in.Due == nil {
		if in.Priority != nil {
			return "Added to today."
		}
		return "Added to Anytime."
	}
	out := "Added for " + relDay(*in.Due, today)
	if in.Minute != nil {
		out += " at " + minuteClock(in.Minute)
	}
	return out + "."
}

func TaskFinished(next *time.Time, today time.Time) string {
	if next == nil {
		return "Done."
	}
	return "Done. The next one is " + relDay(*next, today) + "."
}

func clipped(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return strings.TrimSpace(string(r[:n])) + "…"
}
