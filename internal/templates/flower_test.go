package templates

import (
	"testing"
	"time"

	"github.com/Darlene-13/arete/internal/civil"
	"github.com/Darlene-13/arete/internal/models"
)

func TestYearPetalsFollowTheYear(t *testing.T) {
	activity := map[time.Time]models.Activity{civil.Date(2026, 1, 9): {Total: 1}, civil.Date(2025, 1, 20): {Total: 1}}
	petals := yearPetals(civil.Date(2026, 1, 22), activity)
	if len(petals) != 53 {
		t.Fatalf("%d petals, want 53", len(petals))
	}
	for i, want := range []string{"past", "lived", "past", "now", "ahead"} {
		if petals[len(petals)-1-i].Kind != want {
			t.Errorf("week %d is %s, want %s", i+1, petals[len(petals)-1-i].Kind, want)
		}
	}
	for _, day := range []time.Time{civil.Date(2026, 1, 1), civil.Date(2026, 12, 31), civil.Date(2028, 12, 31)} {
		now := 0
		for _, r := range yearPetals(day, nil) {
			if r.Kind == "now" {
				now++
			}
		}
		if now != 1 {
			t.Errorf("%s marks %d current weeks", day.Format(civil.Layout), now)
		}
	}
}
