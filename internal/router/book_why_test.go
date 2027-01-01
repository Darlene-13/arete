package router

import (
	"net/url"
	"strings"
	"testing"
)

func TestBookKeepsItsWhy(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	form := url.Values{"title": {"Emma"}, "category": {"Literature"}, "status": {"reading"}}
	book, page := c.post("/library", form, 200)
	has(t, page, "Write my why", book+"/edit#why")

	form.Set("version", find(t, c.get(book+"/edit", 200), `name="version" value="(\d+)"`))
	form.Set("why", "To understand <b>people</b>")
	form.Set("aims", "Write sharper dialogue")
	_, page = c.post(book, form, 200)
	has(t, page, "To understand &lt;b&gt;people", "What I want to learn or achieve", "Write sharper dialogue")
	hasNot(t, page, "Write my why")
	has(t, c.get(book+"/edit", 200), "To understand &lt;b&gt;people", "Write sharper dialogue")
	has(t, c.get("/search?q=dialogue", 200), "Emma")

	form.Set("version", find(t, c.get(book+"/edit", 200), `name="version" value="(\d+)"`))
	form.Set("why", strings.Repeat("a", 2001))
	_, page = c.post(book, form, 422)
	has(t, page, "under 2,000 characters", "Write sharper dialogue")
}
