package templates

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
	"uuid"

	"github.com/Darlene-13/arete/internal/models"

	"github.com/Darlene-13/arete"
	"github.com/Darlene-13/arete/internal/civil"
	"github.com/Darlene-13/arete/internal/markdown"
)

var assetVersion = sync.OnceValue(func() string {
	h := sha256.New()
	for _, name := range []string{"app.css", "js/app.js", "js/theme.js", "js/htmx.min.js"} {
		b, err := arete.Public.ReadFile("public/static/" + name)
		if err != nil {
			panic("missing embedded asset " + name)
		}
		h.Write(b)
	}
	return hex.EncodeToString(h.Sum(nil))[:12]
})

func asset(name string) string { return "/static/" + name + "?v=" + assetVersion() }

type Page struct {
	Title, Nav    string
	User          models.Owner
	Notice, Alert string
}

type navItem struct{ Key, Href, Label string }

type navGroup struct {
	Name  string
	Items []navItem
}

var mainNav = []navGroup{
	{"Today", []navItem{{"home", "/command-centre", "Command Centre"}, {"tasks", "/tasks", "To-do"}, {"focus", "/focus", "Focus"}, {"work", "/work", "Work Log"}}},
	{"Becoming", []navItem{{"vision", "/vision", "Vision Board"}, {"goals", "/goals", "Goals"}, {"gym", "/gym", "Gym"}}},
	{"Reflecting", []navItem{{"journal", "/journal", "Journal"}, {"stoic", "/stoic", "Daily Stoic"}, {"chronicle", "/chronicle", "Chronicle"}, {"thinking", "/thinking", "Thinker’s Room"}}},
	{"Learning", []navItem{{"learning", "/learning", "Learning Lab"}, {"library", "/library", "Library"}, {"engineering", "/engineering/backend", "Software Engineering"}, {"global", "/global", "Global Opportunities"}}},
}

var toolNav = []navItem{{"search", "/search", "Search"}, {"trash", "/trash", "Trash"}, {"settings", "/settings", "Settings"}}

var labels = map[string]string{
	"closer": "Moving closer", "not_started": "Not started yet", "stuck": "Stuck", "happened": "It happened",
	"weight_reps": "Weight and reps", "reps": "Reps only", "time": "Time", "distance_time": "Distance and time", "warmup": "Warm-up", "drop": "Drop set", "failure": "To failure",
	"stoic": "Daily Stoic", "free": "Free writing", "daily": "Daily entry", "essay_idea": "Essay idea", "research_question": "Research question",
	"want_to_read": "Want to read", "reading": "Currently reading", "practise": "Practised", "build": "Built", "read": "Read", "watch": "Watched",
	"explain": "Explained", "review": "Reviewed", "satisfaction": "General satisfaction", "released": "Let go",
	models.KindJournal: "Journal", models.KindPath: "Learning path", models.KindProfile: "Global profile",
	"second_bachelors": "Second bachelor’s", "masters_cs": "Master’s in Computer Science", "conversion_masters": "Conversion master’s", "bridge": "Bridge programme",
	"specialised_masters": "Specialised master’s", "research_masters": "Research master’s", "phd": "PhD", "bachelors": "Bachelor’s", "masters": "Master’s",
	"primary": "Primary destination", "secondary": "Secondary destination", "current_home": "Where I live now", "other_type": "Other", "full_tuition": "Full tuition scholarship",
	"partial_tuition": "Partial tuition scholarship", "assessing_eligibility": "Eligibility being assessed", "preparing": "Preparing application", "submitted": "Application submitted",
	"unverified": "Not yet verified", "confirmed": "Confirmed funding", "competitive": "Available but competitive", "after_admission": "Possible after admission",
	"separate_application": "Needs a separate application", "needs_investigation": "Needs further investigation", "no_funding_route": "No funding route yet",
}

func label(key string) string {
	if l, ok := labels[key]; ok {
		return l
	}
	if key == "" {
		return ""
	}
	return strings.ToUpper(key[:1]) + strings.ReplaceAll(key[1:], "_", " ")
}

func href(kind string, id uuid.UUID) string {
	if s, ok := models.SectionByKind(kind); ok {
		return "/global/" + s.Slug + "/" + id.String()
	}
	base := map[string]string{models.KindJournal: "/journal/", models.KindNote: "/thinking/", models.KindGoal: "/goals/", models.KindEvent: "/chronicle/events/",
		models.KindBook: "/library/", models.KindPath: "/learning/", models.KindTopic: "/topics/"}[kind]
	return base + id.String()
}

func iso(d time.Time) string { return d.Format(civil.Layout) }

func isoPtr(d *time.Time) string {
	if d == nil {
		return ""
	}
	return iso(*d)
}

func longDay(d time.Time) string  { return d.Format("Monday, 2 January 2006") }
func shortDay(d time.Time) string { return d.Format("2 Jan 2006") }
func dayHref(d time.Time) string  { return "/chronicle/day/" + iso(d) }

func stamp(t time.Time, u models.Owner) string { return t.In(u.Loc).Format("2 Jan 2006, 15:04") }

func clock(t *time.Time, u models.Owner) string {
	if t == nil {
		return ""
	}
	return t.In(u.Loc).Format("15:04")
}

func eventClock(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("15:04")
}

func eventEnd(day, end time.Time) string {
	if end.Format(civil.Layout) != iso(day) {
		return end.Format("15:04") + " the next day"
	}
	return end.Format("15:04")
}

func eventDefault(month, today time.Time) time.Time {
	if month.Year() == today.Year() && month.Month() == today.Month() {
		return today
	}
	return month
}

func relDay(d, today time.Time) string {
	switch n := int(d.Sub(today).Hours() / 24); {
	case n == 0:
		return "today"
	case n == 1:
		return "tomorrow"
	case n == -1:
		return "yesterday"
	case n > 1 && n < 7:
		return d.Format("Monday")
	case d.Year() == today.Year():
		return d.Format("Mon 2 Jan")
	default:
		return shortDay(d)
	}
}

func capitalised(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[n:]
}

func ownTask(t Task) Task {
	t.GoalTitle = nil
	return t
}

func Greeting(u models.Owner) string {
	name := ""
	if u.DisplayName != "" {
		name = ", " + u.DisplayName
	}
	switch h := time.Now().In(u.Loc).Hour(); {
	case h >= 5 && h < 12:
		return "Good morning" + name
	case h >= 12 && h < 17:
		return "Good afternoon" + name
	default:
		return "Good evening" + name
	}
}

func knownZone(u models.Owner) string {
	if u.DisplayName == "" {
		return ""
	}
	return u.Timezone
}

func plural(n int64, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.FormatInt(n, 10) + " " + many
}

func duration(minutes int64) string {
	h, m := minutes/60, minutes%60
	switch {
	case h == 0:
		return fmt.Sprintf("%d min", m)
	case m == 0:
		return fmt.Sprintf("%d h", h)
	}
	return fmt.Sprintf("%d h %d min", h, m)
}

func titleOr(title, fallback string) string {
	if strings.TrimSpace(title) == "" {
		return fallback
	}
	return title
}

func entryTitle(title string, day time.Time) string {
	return titleOr(title, day.Format("Monday, 2 January"))
}

func excerpt(s string, n int) string { return markdown.Excerpt(s, n) }

func rendered(s string) (string, error) { return markdown.Render(s) }

func deref[T any](p *T) string {
	if p == nil {
		return ""
	}
	return fmt.Sprint(*p)
}

func num(n int) string { return strconv.Itoa(n) }

func percent(page int32, pages *int32) int {
	if pages == nil || *pages == 0 {
		return 0
	}
	return min(100, int(page)*100/int(*pages))
}

func levelName(n int) string { return models.LearningLevels[n] }

func intensity(n int64) string {
	switch {
	case n == 0:
		return "0"
	case n == 1:
		return "1"
	case n <= 3:
		return "2"
	case n <= 6:
		return "3"
	}
	return "4"
}

var sources = []string{"journal", "task", "habit", "reading", "study", "workout", "event"}

var sourceNames = map[string][2]string{"journal": {"journal entry", "journal entries"}, "task": {"task done", "tasks done"}, "habit": {"habit kept", "habits kept"},
	"reading": {"reading session", "reading sessions"}, "study": {"study session", "study sessions"}, "workout": {"workout", "workouts"}, "event": {"event", "events"}}

func KnownSource(s string) bool { return slices.Contains(sources, s) }

func activityText(a models.Activity) string {
	var parts []string
	for _, s := range sources {
		if n := a.Sources[s]; n > 0 {
			parts = append(parts, plural(n, sourceNames[s][0], sourceNames[s][1]))
		}
	}
	return strings.Join(parts, ", ")
}

func sourceLabel(s string) string {
	n := sourceNames[s][1]
	return strings.ToUpper(n[:1]) + n[1:]
}

func yearOf(d time.Time) string { return strconv.Itoa(d.Year()) }

type tick struct {
	X, Y, H int
	Class   string
}

func yearTicks(today time.Time, activity map[time.Time]models.Activity) []tick {
	var out []tick
	for i, d := 0, civil.Date(today.Year(), time.January, 1); d.Year() == today.Year(); i, d = i+1, d.AddDate(0, 0, 1) {
		n := int(min(activity[d].Total, 8))
		t := tick{X: i * 4, H: 6, Class: "tick-past"}
		switch {
		case d.Equal(today):
			t.H, t.Class = 56, "tick-today"
		case d.After(today):
			t.H, t.Class = 3, "tick-ahead"
		case n > 0:
			t.H, t.Class = 10+n*5, "tick-lived"
		}
		t.Y = 56 - t.H
		out = append(out, t)
	}
	return out
}

func daysRecorded(a map[time.Time]models.Activity) int64 {
	var n int64
	for _, v := range a {
		if v.Total > 0 {
			n++
		}
	}
	return n
}

func yearDays(d time.Time) int { return civil.Date(d.Year(), 12, 31).YearDay() }

func months(year int) []time.Time {
	out := make([]time.Time, 12)
	for i := range out {
		out[i] = civil.Date(year, time.Month(i+1), 1)
	}
	return out
}

var months3 = []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}

func spine(id uuid.UUID) string { return "cover-" + strconv.Itoa(int(id[15])%5) }

func overdue(t Task, today time.Time) bool {
	return t.CompletedAt == nil && t.DueDay != nil && t.DueDay.Before(today)
}

func isToday(t Task, today time.Time) bool {
	return t.PriorityDay != nil && !t.PriorityDay.After(today)
}

func uuidText(id *uuid.UUID) string {
	if id == nil {
		return ""
	}
	return id.String()
}

func queryEscape(s string) string { return url.QueryEscape(s) }
