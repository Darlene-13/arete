package router

import (
	"net/url"
	"strings"
	"testing"
)

func TestChronicleKeepsEventTimesWhenTimezoneChanges(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	c.post("/chronicle/events", url.Values{"title": {"Dinner"}, "day": {"2026-11-20"}, "from": {"19:00"}, "to": {"21:15"}}, 200)
	c.post("/settings/profile", url.Values{"name": {"Ada"}, "timezone": {"America/New_York"}, "day_starts_at": {"0"}}, 200)
	day := c.get("/chronicle/day/2026-11-20", 200)
	has(t, day, "19:00", "21:15")
	id := find(t, day, `href="/chronicle/events/([0-9a-f-]+)"`)
	has(t, c.get("/chronicle/events/"+id, 200), `value="19:00"`, `value="21:15"`)
}

func TestChronicleEventsMayEndAfterMidnight(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	_, page := c.post("/chronicle/events", url.Values{"title": {"New Year"}, "day": {"2026-12-31"}, "from": {"21:00"}, "to": {"01:30"}}, 200)
	has(t, page, "21:00", "01:30 the next day")
	id := find(t, page, `href="/chronicle/events/([0-9a-f-]+)"`)
	has(t, c.get("/chronicle/events/"+id, 200), `value="21:00"`, `value="01:30"`)
}

func TestChronicleLinksKeepTheirPlace(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	month := c.get("/chronicle?month=2026-03", 200)
	has(t, month, "/chronicle/events/new?day=2026-03-01")
	has(t, c.get("/chronicle/events/new?day=2026-03-01", 200), `href="/chronicle/day/2026-03-01"`)
	has(t, c.get("/chronicle/day/2026-03-14", 200), `href="/chronicle?month=2026-03"`)
	c.get("/chronicle/year/2026?source=nonsense", 404)

	_, page := c.post("/chronicle/events", url.Values{"title": {"Talk"}, "day": {"2026-03-14"}}, 200)
	id := find(t, page, `href="/chronicle/events/([0-9a-f-]+)"`)
	res, page := c.do("POST", "/chronicle/events/"+id, url.Values{"version": {"1"}, "title": {""}, "day": {"2026-03-14"}}, nil)
	if res.StatusCode != 422 || !strings.Contains(page, `id="connections"`) || !strings.Contains(page, `href="/chronicle/day/2026-03-14"`) {
		t.Errorf("a rejected edit lost its connections or its way back (%d)", res.StatusCode)
	}
	p, _ := c.post("/entities/"+id+"/trash", nil, 200)
	if p != "/chronicle/day/2026-03-14" {
		t.Errorf("trashing an event led to %s", p)
	}
}
