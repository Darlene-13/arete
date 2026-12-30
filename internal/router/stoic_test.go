package router

import (
	"net/url"
	"testing"
	"time"
	"uuid"
)

func TestDailyStoic(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	nairobi, _ := time.LoadLocation("Africa/Nairobi")
	now := time.Now().In(nairobi)
	today := now.Format("2006-01-02")
	has(t, c.get("/command-centre", 200), "Write today’s reflection")
	page := c.get("/stoic/day/"+today, 200)
	has(t, page, "Title of the day’s reading", `name="type" value="stoic"`, `data-home="/stoic"`)
	id := find(t, page, `action="/journal/([0-9a-f-]+)"`)
	c.post("/journal/"+id, url.Values{"version": {"0"}, "type": {"stoic"}, "day": {today}, "title": {"Control and choice"}, "body": {"Only my own answer."}}, 200)
	has(t, c.get("/stoic", 200), "Control and choice", "Only my own answer.", "1 day written", "Keep writing")
	if at, _ := c.do("GET", "/stoic/day/"+today, nil, nil); at.Request.URL.Path != "/journal/"+id {
		t.Fatal("a second page was offered for the same day", at.Request.URL)
	}
	home := c.get("/command-centre", 200)
	has(t, home, "Read what you wrote today", "You haven’t written today.")
	hasNot(t, c.get("/journal", 200), "Control and choice")
	has(t, c.get("/journal?type=stoic", 200), "Control and choice")
	has(t, c.get("/journal?q=choice", 200), "Control and choice")
	has(t, c.get("/chronicle/day/"+today, 200), "Control and choice")

	if now.Month() != time.February || now.Day() != 29 {
		c.post("/journal/"+uuid.NewV7().String(), url.Values{"version": {"0"}, "type": {"stoic"}, "day": {now.AddDate(-1, 0, 0).Format("2006-01-02")}, "title": {"A year ago"}}, 200)
		has(t, c.get("/stoic", 200), "A year ago", "1 day written")
	}
	c.post("/entities/"+id+"/trash", nil, 200)
	has(t, c.get("/stoic/day/"+today, 200), "Title of the day’s reading")
	c.get("/stoic/day/never", 404)
}
