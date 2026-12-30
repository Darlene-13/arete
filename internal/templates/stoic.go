package templates

import (
	"time"

	"github.com/Darlene-13/arete/internal/models"
)

type StoicData struct {
	Today   time.Time
	Year    int
	Entries models.StoicYear
}

func stoicHref(day time.Time) string { return "/stoic/day/" + iso(day) }

func (d StoicData) dayTitle(day time.Time) string {
	if e, ok := d.Entries.Days[day]; ok {
		return day.Format("2 January") + ": " + titleOr(e.Title, "written")
	}
	return day.Format("2 January") + ": not written"
}

func (d StoicData) heat(day time.Time) string {
	if _, ok := d.Entries.Days[day]; ok {
		return "heat-3"
	}
	return "heat-0"
}

func (f JournalForm) home() string {
	if f.Type == models.JournalStoic {
		return "/stoic"
	}
	return "/journal"
}

func (f JournalForm) titleHint() string {
	if f.Type == models.JournalStoic {
		return "Title of the day’s reading"
	}
	return "Title, if it needs one"
}

func (f JournalForm) bodyHint() string {
	if f.Type == models.JournalStoic {
		return models.StoicQuestion(f.Day)
	}
	return "Begin anywhere"
}
