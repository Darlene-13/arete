package router

import (
	"net/url"
	"testing"
	"time"
	"uuid"
)

func TestFocus(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	c.post("/tasks", url.Values{"title": {"Read chapter three"}, "quick": {"1"}}, 200)
	has(t, c.get("/focus", 200), "What do you want to focus on?", "Read chapter three", `data-today="0"`)
	has(t, c.get("/focus/record", 200), "Your focus time will appear here")
	id := uuid.NewV7().String()
	form := url.Values{"id": {id}, "label": {"  Read   chapter three "}, "started": {time.Now().UTC().Format(time.RFC3339)}, "seconds": {"1500"}}
	for range 2 {
		_, body := c.post("/focus/sessions", form, 200)
		has(t, body, `"today":1500`)
	}
	form.Set("id", uuid.NewV7().String())
	form.Set("task_id", uuid.NewV7().String())
	form.Set("label", "read chapter Three")
	c.post("/focus/sessions", form, 200)
	has(t, c.get("/focus/record", 200), "50 min", "2 sessions", "1 day", "Where the time went")
	has(t, c.get("/command-centre", 200), "50 min focused today")

	c.post("/focus/sessions/"+id+"/delete", nil, 200)
	has(t, c.get("/focus", 200), `data-today="1500"`)
	c.post("/focus/sessions/"+id+"/delete", nil, 404)
}

func TestFocusShowsTheToDoList(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	has(t, c.get("/focus", 200), "Add a task", "Nothing on your list")
	c.post("/tasks", url.Values{"title": {"Water the plants"}, "quick": {"1"}, "today": {"1"}}, 200)
	c.post("/tasks", url.Values{"title": {"Call the bank tomorrow"}, "quick": {"1"}, "today": {"1"}}, 200)
	list := c.get("/focus/tasks", 200)
	has(t, list, "Today</h3>", "Upcoming</h3>", "Water the plants", "Call the bank")
	hasNot(t, list, "<html", "Done today")
	id := find(t, list, `value="Water the plants" data-id="([0-9a-f-]+)"`)
	c.post("/tasks/"+id+"/done", url.Values{"done": {"1"}}, 200)
	list = c.get("/focus/tasks", 200)
	has(t, list, "Done today", "Water the plants")
	hasNot(t, list, `value="Water the plants"`, "Today</h3><ul><li><label><input type=\"checkbox\" data-tick=\""+id)
}

func TestFocusRefusesBadSessions(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	now := time.Now().UTC()
	for name, change := range map[string][2]string{
		"too short": {"seconds", "59"}, "too long": {"seconds", "14401"}, "tomorrow": {"started", now.Add(24 * time.Hour).Format(time.RFC3339)},
		"no start": {"started", ""}, "no id": {"id", ""},
	} {
		form := url.Values{"id": {uuid.NewV7().String()}, "started": {now.Format(time.RFC3339)}, "seconds": {"600"}}
		form.Set(change[0], change[1])
		c.post("/focus/sessions", form, 200)
		if page := c.get("/focus", 200); find(t, page, `data-today="(\d+)"`) != "0" {
			t.Fatal(name, "was saved")
		}
	}
}
