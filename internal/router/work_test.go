package router

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestWorkLog(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	nairobi, _ := time.LoadLocation("Africa/Nairobi")
	now := time.Now().In(nairobi)
	today, yesterday := now.Format("2006-01-02"), now.AddDate(0, 0, -1).Format("2006-01-02")
	c.post("/work", url.Values{"day": {today}, "what": {"Fixed the login page"}, "why": {"People were locked out"}, "project": {"Website"}}, 200)
	at, page := c.post("/work", url.Values{"day": {yesterday}, "what": {"Drafted the report"}, "pending": {"Waiting on figures"}}, 200)
	if at != "/work" {
		t.Fatal(at)
	}
	has(t, page, "Drafted the report", "Waiting on figures", "Mark finished")
	page = c.get("/work", 200)
	has(t, page, "Fixed the login page", "People were locked out", "Website", "Drafted the report")
	hasNot(t, page, "Finished from earlier days")
	has(t, c.get("/command-centre", 200), "1 thing pending")
	has(t, c.get("/work/week?day="+today, 200), "Why: People were locked out", "Still pending", "Pending: Waiting on figures")
	has(t, c.get("/work/search?q=FIGURES", 200), "Drafted the report")
	hasNot(t, c.get("/work/search?q=100%25", 200), "Drafted the report")

	id := find(t, c.get("/work/search?q=figures", 200), `action="/work/([0-9a-f-]+)/done"`)
	c.post("/work/"+id+"/done", url.Values{"done": {"1"}}, 200)
	page = c.get("/work", 200)
	has(t, page, "Finished from earlier days", "Nothing pending", "Reopen")
	c.post("/work/"+id, url.Values{"day": {yesterday}, "what": {"Drafted the yearly report"}, "done": {"1"}}, 200)
	has(t, c.get("/work", 200), "Drafted the yearly report", "Finished from earlier days")
	c.post("/work/"+id+"/done", url.Values{"done": {"0"}}, 200)
	hasNot(t, c.get("/work", 200), "Nothing pending")
	c.post("/work/"+id+"/delete", nil, 200)
	c.get("/work/"+id+"/edit", 404)
}

func TestWorkLogKeepsWhatYouTypedWhenRefused(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	today := time.Now().UTC().Format("2006-01-02")
	_, page := c.post("/work", url.Values{"day": {today}, "what": {" "}, "why": {"A reason worth keeping"}}, 422)
	has(t, page, "Write what you did.", "A reason worth keeping")
	_, page = c.post("/work", url.Values{"day": {"2999-01-01"}, "what": {"From the future"}}, 422)
	has(t, page, "Choose today or an earlier day.", "From the future")
	_, page = c.post("/work", url.Values{"day": {today}, "what": {strings.Repeat("a", 2001)}}, 422)
	has(t, page, "under 2,000 characters")
}
