package templates

import (
	"fmt"
	"math"
	"time"

	"github.com/Darlene-13/arete/internal/civil"
	"github.com/Darlene-13/arete/internal/models"
)

const goldenAngle = 137.508

type petal struct{ Kind, Place, Path, Vein, Bloom string }

func yearPetals(today time.Time, activity map[time.Time]models.Activity) []petal {
	week := func(d time.Time) int { return (d.YearDay() - 1) / 7 }
	recorded := map[int]bool{}
	for day, a := range activity {
		if day.Year() == today.Year() && a.Total > 0 {
			recorded[week(day)] = true
		}
	}
	var out []petal
	for w := week(civil.Date(today.Year(), time.December, 31)); w >= 0; w-- {
		kind := "past"
		switch {
		case w == week(today):
			kind = "now"
		case w > week(today):
			kind = "ahead"
		case recorded[w]:
			kind = "lived"
		}
		spread := math.Sqrt(float64(w))
		length, half := 110+80*spread, 52+17*spread
		out = append(out, petal{
			Kind:  kind,
			Place: fmt.Sprintf("translate(1000 1000) rotate(%.1f) translate(0 %.0f)", math.Mod(float64(w)*goldenAngle, 360), -38*spread),
			Path: fmt.Sprintf("M0 0C%.0f %.0f %.0f %.0f 0 %.0fC%.0f %.0f %.0f %.0f 0 0Z",
				half*0.9, -length*0.3, half*1.5, -length*0.8, -length, -half*1.5, -length*0.8, -half*0.9, -length*0.3),
			Vein:  fmt.Sprintf("M0 %.0fV%.0f", -length*0.5, -length*0.86),
			Bloom: fmt.Sprintf("bloom-%d", w/9),
		})
	}
	return out
}
