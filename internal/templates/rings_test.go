package templates

import (
	"testing"
	"time"

	"github.com/Darlene-13/arete/internal/civil"
	"github.com/Darlene-13/arete/internal/models"
)

func TestYearRingsFollowTheYear(t *testing.T) {
	activity := map[time.Time]models.Activity{civil.Date(2026, 1, 9): {Total: 1}, civil.Date(2025, 1, 20): {Total: 1}}
	rings := yearRings(civil.Date(2026, 1, 22), activity)
	if len(rings) != 53 {
		t.Fatalf("%d rings, want 53", len(rings))
	}
	for i, want := range []string{"ring-past", "ring-lived", "ring-past", "ring-now", "ring-ahead"} {
		if rings[i].Class != want {
			t.Errorf("week %d is %s, want %s", i+1, rings[i].Class, want)
		}
	}
	for _, day := range []time.Time{civil.Date(2026, 1, 1), civil.Date(2026, 12, 31), civil.Date(2028, 12, 31)} {
		now := 0
		for _, r := range yearRings(day, nil) {
			if r.Class == "ring-now" {
				now++
			}
		}
		if now != 1 {
			t.Errorf("%s marks %d current weeks", day.Format(civil.Layout), now)
		}
	}
}
