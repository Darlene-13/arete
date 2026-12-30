package router

import (
	"net/http"
	"net/url"
	"testing"
)

func TestToDo(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	_, page := c.post("/tasks", url.Values{"quick": {"1"}, "title": {"Ring the dentist tomorrow 10am #Personal"}, "notes": {"Ask about <fees>"}}, 200)
	has(t, page, "Added for tomorrow at 10:00.")
	has(t, c.get("/tasks?view=upcoming", 200), "Ring the dentist", "Ask about &lt;fees&gt;", "Tomorrow", "Personal")
	hasNot(t, c.get("/tasks", 200), "Ring the dentist")
	c.post("/tasks", url.Values{"quick": {"1"}, "today": {"1"}, "title": {"Tidy desk"}}, 200)
	page = c.get("/tasks", 200)
	has(t, page, "Tidy desk")
	id := find(t, page, `action="/tasks/([0-9a-f-]+)/done"`)
	res, _ := c.do("POST", "/tasks/"+id+"/done", url.Values{"done": {"1"}}, map[string]string{"HX-Request": "true"})
	if res.StatusCode != http.StatusNoContent || res.Header.Get("X-Notice") != "Done." {
		t.Fatal(res.StatusCode, res.Header)
	}
	page = c.get("/tasks", 200)
	has(t, page, "1 done today", "Everything for today is done.")
	hasNot(t, page, "Tidy desk")
	has(t, c.get("/tasks?view=done&q=tidy", 200), "Tidy desk")
	hasNot(t, c.get("/tasks?view=done&q=nothing", 200), "Tidy desk")
	c.post("/tasks/"+id+"/done", nil, 200)
	has(t, c.get("/tasks", 200), "Tidy desk")
	_, page = c.post("/tasks/"+id, url.Values{"title": {""}, "notes": {"kept words"}}, http.StatusUnprocessableEntity)
	has(t, page, "Describe the task.", "kept words")

	page = c.get("/tasks/categories", 200)
	has(t, page, "Work", "Personal", "Study", "Health", "Errands")
	category := find(t, page, `action="/tasks/categories/([0-9a-f-]+)"`)
	_, page = c.post("/tasks/categories/"+category, url.Values{"name": {"Study"}, "colour": {"1"}}, 200)
	has(t, page, "You already have a category called Study.")
	c.post("/tasks/categories/"+category+"/delete", nil, 200)
	hasNot(t, c.get("/tasks/categories", 200), category)
}

func TestGym(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	has(t, c.get("/gym", 200), "Start an empty workout")
	exercise, _ := c.post("/gym/exercises", url.Values{"name": {"Zercher squat"}, "measure": {"weight_reps"}, "muscle": {"quads"}}, 200)
	workout, _ := c.post("/gym/workouts", nil, 200)
	id := find(t, exercise, `([0-9a-f-]{36})`)
	_, page := c.post(workout+"/exercises", url.Values{"exercise_id": {id}}, 200)
	form := find(t, page, `action="(/gym/workout-exercises/[0-9a-f-]+/sets)"`)
	_, page = c.post(form, url.Values{"kind": {"normal"}, "weight": {"heavy"}, "reps": {"5"}}, 200)
	has(t, page, "Enter a number such as 42.5.")
	_, page = c.post(form, url.Values{"kind": {"normal"}, "weight": {"42,5"}, "reps": {"8"}}, 200)
	has(t, page, "42.5 kg × 8", `value="42.5"`)
	_, page = c.post(workout+"/finish", nil, 200)
	has(t, page, "Workout finished.", "42.5 kg × 8")
	hasNot(t, page, "Log set")
	has(t, c.get(exercise, 200), "Your bests", "53.8 kg")
	has(t, c.get("/gym", 200), "340 kg", "Quads")
	has(t, c.get("/gym/history", 200), "1 exercise, 1 set, 340 kg lifted")
	_, page = c.post("/gym/weight", url.Values{"day": {"2026-01-05"}, "weight": {"61.4"}}, 200)
	has(t, page, "61.4 kg")
	for _, p := range []string{"/gym/routines", "/gym/exercises", "/gym/exercises/new", exercise + "/edit", workout + "?edit=1"} {
		c.get(p, 200)
	}
	c.post(workout+"/delete", nil, 200)
	hasNot(t, c.get("/gym/history", 200), "340 kg")
}
