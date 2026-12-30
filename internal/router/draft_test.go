package router

import (
	"net/url"
	"testing"
	"uuid"
)

func TestDrafts(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	has(t, c.get("/journal/new", 200), "Save as draft", `data-draft="1"`)
	path := "/journal/" + uuid.NewV7().String()
	form := url.Values{"version": {"0"}, "type": {"gratitude"}, "day": {"2026-12-30"}, "title": {"Half a thought"}, "body": {"More tomorrow"}, "draft": {"1"}}
	at, page := c.post(path, form, 200)
	if at != "/journal" {
		t.Fatal(at)
	}
	has(t, page, "Draft saved.", "Drafts", `href="`+path+`/edit"`)
	hasNot(t, page, "entry-card")
	has(t, c.get("/command-centre", 200), "Pick up where you left off", "Half a thought")
	has(t, c.get(path, 200), "Continue writing")
	has(t, c.get(path+"/edit", 200), "More tomorrow", `data-draft="1"`)
	has(t, c.get("/journal?q=thought", 200), "Half a thought", ">Draft<")

	form.Set("version", "1")
	form.Set("draft", "0")
	if at, _ := c.post(path, form, 200); at != path {
		t.Fatal(at)
	}
	page = c.get("/journal", 200)
	has(t, page, "Half a thought", "entry-card")
	hasNot(t, page, "Drafts")
	hasNot(t, c.get("/command-centre", 200), "Pick up where you left off")
}
