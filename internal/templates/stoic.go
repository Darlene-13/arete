package templates

import (
	"time"
	"uuid"

	"github.com/Darlene-13/arete/internal/models"
	"github.com/Darlene-13/arete/internal/postgres/db"
)

type StoicData struct {
	Today   time.Time
	Year    int
	Entries models.StoicYear
}

func stoicHref(day time.Time) string { return "/stoic/day/" + iso(day) }

func (d StoicData) dayTitle(day time.Time) string {
	if e, ok := d.Entries.Days[day]; ok {
		return day.Format("2 January") + ": " + titleOr(e.Title, "written") + draftMark(e.Draft)
	}
	return day.Format("2 January") + ": not written"
}

func (d StoicData) heat(day time.Time) string {
	if _, ok := d.Entries.Days[day]; ok {
		if d.Entries.Days[day].Draft {
			return "heat-1"
		}
		return "heat-3"
	}
	return "heat-0"
}

func (f JournalForm) Home() string {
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

func draftMark(draft bool) string {
	if draft {
		return " (draft)"
	}
	return ""
}

func entryHref(id uuid.UUID, draft bool) string {
	if draft {
		return "/journal/" + id.String() + "/edit"
	}
	return "/journal/" + id.String()
}

func EntryHref(e db.ListJournalEntriesRow) string { return entryHref(e.ID, e.Draft) }

func draftFlag(draft bool) string {
	if draft {
		return "1"
	}
	return "0"
}

func editText(draft bool) string {
	if draft {
		return "Continue writing"
	}
	return "Edit"
}
