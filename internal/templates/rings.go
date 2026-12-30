package templates

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/Darlene-13/arete/internal/civil"
	"github.com/Darlene-13/arete/internal/models"
)

const (
	ringCentre = 1000
	ringPoints = 40
)

type ring struct{ Path, Class string }

func yearRings(today time.Time, activity map[time.Time]models.Activity) []ring {
	start := civil.Date(today.Year(), time.January, 1)
	week := func(d time.Time) int { return (d.YearDay() - 1) / 7 }
	recorded := map[int]bool{}
	for day, a := range activity {
		if day.Year() == start.Year() && a.Total > 0 {
			recorded[week(day)] = true
		}
	}
	var out []ring
	radius := 34.0
	for w := 0; w <= week(civil.Date(today.Year(), time.December, 31)); w++ {
		r := ring{Path: ringPath(radius, w), Class: "ring-past"}
		switch {
		case w == week(today):
			r.Class = "ring-now"
		case w > week(today):
			r.Class = "ring-ahead"
		case recorded[w]:
			r.Class = "ring-lived"
		}
		out = append(out, r)
		radius += 15.5 + 4.5*math.Sin(float64(w)*1.9) + 2.5*math.Sin(float64(w)*0.7)
	}
	return out
}

func ringPath(radius float64, week int) string {
	x, y := make([]float64, ringPoints), make([]float64, ringPoints)
	for i := range ringPoints {
		a := 2 * math.Pi * float64(i) / ringPoints
		r := radius * (1 + 0.042*math.Sin(2*a+0.6) + 0.026*math.Sin(3*a+2.1) + 0.011*math.Sin(5*a+0.4))
		r += 2.6 * math.Sin(6*a+float64(week)*0.45)
		x[i], y[i] = ringCentre+r*math.Cos(a), ringCentre+r*math.Sin(a)
	}
	var b strings.Builder
	for i := range ringPoints {
		n := (i + 1) % ringPoints
		mx, my := (x[i]+x[n])/2, (y[i]+y[n])/2
		if i == 0 {
			fmt.Fprintf(&b, "M%.0f %.0f", (x[ringPoints-1]+x[0])/2, (y[ringPoints-1]+y[0])/2)
		}
		fmt.Fprintf(&b, "Q%.0f %.0f %.0f %.0f", x[i], y[i], mx, my)
	}
	return b.String() + "Z"
}
