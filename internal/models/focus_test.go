package models

import (
	"testing"
	"time"

	"github.com/Darlene-13/arete/internal/civil"
)

func focusDays(seconds map[string]int) map[time.Time]FocusDay {
	out := map[time.Time]FocusDay{}
	for s, n := range seconds {
		day, _ := civil.Parse(s)
		out[day] = FocusDay{Day: day, Seconds: n, Sessions: 1}
	}
	return out
}

func TestSummariseFocus(t *testing.T) {
	t.Parallel()
	wednesday := civil.Date(2026, 12, 30)
	got := summariseFocus(focusDays(map[string]int{"2026-12-30": 1500, "2026-12-29": 3000, "2026-12-28": 600, "2026-12-27": 6000, "2026-12-25": 60}), wednesday)
	if got.Today != 1500 || got.Week != 5100 || got.SessionsWeek != 3 || got.Streak != 4 {
		t.Fatalf("%+v", got)
	}
	if !got.Best.Day.Equal(civil.Date(2026, 12, 27)) || len(got.Days) != focusChartDays || !got.Days[13].Day.Equal(wednesday) {
		t.Fatalf("%+v", got)
	}
	if n := summariseFocus(focusDays(map[string]int{"2026-12-29": 60, "2026-12-28": 60}), wednesday).Streak; n != 2 {
		t.Fatal("a streak should last until today is over", n)
	}
	if n := summariseFocus(focusDays(map[string]int{"2026-12-28": 60}), wednesday).Streak; n != 0 {
		t.Fatal("a missed day should end the streak", n)
	}
}
