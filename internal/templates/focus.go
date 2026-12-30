package templates

import (
	"time"

	"github.com/Darlene-13/arete/internal/models"
)

type FocusData struct {
	User    models.Owner
	Today   time.Time
	Seconds int
	Plan    models.TaskPlan
	Done    []models.Task
}

type focusGroup struct {
	Name  string
	Tasks []models.Task
}

func (d FocusData) groups() (out []focusGroup) {
	for _, g := range []focusGroup{{"Overdue", d.Plan.Overdue}, {"Today", d.Plan.Today}, {"Anytime", d.Plan.Anytime}, {"Upcoming", d.Plan.Upcoming}, {"Done today", d.Done}} {
		if len(g.Tasks) > 0 {
			out = append(out, g)
		}
	}
	return out
}

func (d FocusData) line() string { return footerWords[d.Today.YearDay()%len(footerWords)].Word }

type focusChoice struct{ Key, Label string }

var (
	focusFaces  = []focusChoice{{"flip", "Flip"}, {"digital", "Digital"}, {"classic", "Classic"}}
	focusScenes = []focusChoice{{"espresso", "Espresso"}, {"library", "Library"}, {"dusk", "Golden dusk"}, {"garden", "Olive garden"}, {"cream", "Cream"}, {"black", "Black"}}
	focusGlows  = []focusChoice{{"amber", "Amber"}, {"olive", "Olive"}, {"blue", "Blue"}}
	focusSounds = []focusChoice{{"off", "Quiet"}, {"rain", "Rain"}, {"hum", "Soft hum"}}
	focusViews  = []focusChoice{{"home", "Clock"}, {"focus", "Focus"}, {"ambient", "Ambient"}}
	focusPhases = []focusChoice{{"focus", "Focus"}, {"short", "Short break"}, {"long", "Long break"}}
	weekLetters = []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
)

func focusTime(seconds int) string { return duration(int64(seconds) / 60) }

func focusBars(days []models.FocusDay) chart {
	bars := make([]bar, len(days))
	for i, d := range days {
		bars[i] = bar{Value: float64(d.Seconds / 60), Label: num(d.Seconds / 60), Title: shortDay(d.Day) + ": " + focusTime(d.Seconds)}
	}
	return barChart("Minutes focused each day", days[0].Day.Format("2 Jan"), "Today", bars)
}

func focusShare(seconds, most int32) string {
	return px(100 * float64(seconds) / float64(max(1, most)))
}
