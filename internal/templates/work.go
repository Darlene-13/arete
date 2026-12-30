package templates

import (
	"net/url"
	"time"
	"uuid"

	"github.com/Darlene-13/arete/internal/models"
)

type WorkPage struct {
	Today, Day time.Time
	Log        models.WorkDay
	Pending    []models.WorkItem
	Projects   []string
	In         models.WorkInput
	Alert      string
	Errors     map[string]string
}

type WorkWeekPage struct {
	Today, Start time.Time
	Days         []models.WorkDay
	Pending      []models.WorkItem
}

func (d WorkWeekPage) empty() bool {
	for _, day := range d.Days {
		if !day.Empty() {
			return false
		}
	}
	return true
}

func (d WorkWeekPage) current() bool { return d.Start.AddDate(0, 0, 7).After(d.Today) }

func (d WorkWeekPage) lastDay() time.Time {
	if d.current() {
		return d.Today
	}
	return d.Start.AddDate(0, 0, 6)
}

func (d WorkWeekPage) text() string {
	if d.current() {
		return models.WorkSummary(d.Days, d.Pending)
	}
	return models.WorkSummary(d.Days, nil)
}

type WorkSearchPage struct {
	Today time.Time
	Query string
	Page  int
	More  bool
	Items []models.WorkItem
}

func (d WorkSearchPage) base() string {
	return "/work/search?" + url.Values{"q": {d.Query}}.Encode() + "&"
}

type WorkForm struct {
	ID       uuid.UUID
	Today    time.Time
	In       models.WorkInput
	Projects []string
	Alert    string
	Errors   map[string]string
}

func WorkHref(day time.Time) string { return "/work?day=" + iso(day) }

func workWeekHref(day time.Time) string { return "/work/week?day=" + iso(day) }

func workStatus(w models.WorkItem, today time.Time) string {
	switch {
	case w.DoneDay == nil:
		return "Pending"
	case w.DoneDay.Equal(w.Day):
		return "Done"
	}
	return "Finished " + relDay(*w.DoneDay, today)
}
