package templates

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/models"
	"github.com/Darlene-13/arete/internal/postgres/db"
)

type GymData struct {
	Today    time.Time
	Open     *db.Workout
	Routines []models.Routine
	Summary  models.GymSummary
	Recent   []db.ListWorkoutsRow
}

type WorkoutData struct {
	Today     time.Time
	User      models.Owner
	Workout   models.Workout
	Exercises []db.ListExercisesRow
	Edit      bool
}

type ExerciseForm struct {
	Action, Cancel string
	In             models.ExerciseInput
	Errors         fault.Invalid
	Alert          string
}

var gymTabs = [][3]string{{"overview", "/gym", "Overview"}, {"history", "/gym/history", "Workouts"}, {"routines", "/gym/routines", "Routines"},
	{"exercises", "/gym/exercises", "Exercises"}, {"weight", "/gym/weight", "Body weight"}}

var restLengths = [][2]string{{"0", "Off"}, {"45", "0:45"}, {"60", "1:00"}, {"90", "1:30"}, {"120", "2:00"}, {"180", "3:00"}, {"300", "5:00"}}

func (d GymData) week() models.GymWeek { return d.Summary.Weeks[len(d.Summary.Weeks)-1] }

func (d GymData) recent() []db.ListWorkoutsRow { return d.Recent[:min(5, len(d.Recent))] }

func decimal(n float64) string {
	return strconv.FormatFloat(math.Round(n*100)/100, 'f', -1, 64)
}

func kg(grams int) string { return decimal(float64(grams) / 1000) }

func km(metres int) string { return decimal(float64(metres) / 1000) }

func thousands(n int64) string {
	s := strconv.FormatInt(n, 10)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func volumeText(v int64) string { return thousands((v+500)/1000) + " kg" }

func timed(seconds int) string {
	if seconds >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", seconds/3600, seconds/60%60, seconds%60)
	}
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}

func setText(s models.GymSet) string {
	switch s.Measure {
	case models.MeasureWeightReps:
		if s.Grams == nil || s.Reps == nil {
			return ""
		}
		return kg(int(*s.Grams)) + " kg × " + deref(s.Reps)
	case models.MeasureReps:
		if s.Grams != nil && *s.Grams > 0 {
			return "+" + kg(int(*s.Grams)) + " kg × " + deref(s.Reps)
		}
		return plural(int64(*s.Reps), "rep", "reps")
	case models.MeasureTime:
		return timed(int(*s.Seconds))
	}
	var parts []string
	if s.Metres != nil {
		parts = append(parts, km(int(*s.Metres))+" km")
	}
	if s.Seconds != nil {
		parts = append(parts, timed(int(*s.Seconds)))
	}
	return strings.Join(parts, " in ")
}

func setsText(sets []models.GymSet) string {
	var parts []string
	for _, s := range sets {
		if s.Kind != models.SetWarmup {
			parts = append(parts, setText(s))
		}
	}
	return strings.Join(parts, ", ")
}

func setName(sets []models.LoggedSet, i int) string {
	if sets[i].Kind != "normal" {
		return label(sets[i].Kind)
	}
	n := 0
	for _, s := range sets[:i+1] {
		if s.Kind != models.SetWarmup {
			n++
		}
	}
	return "Set " + num(n)
}

func planText(sets int16, target string) string {
	if sets == 0 {
		return target
	}
	out := plural(int64(sets), "set", "sets")
	if target != "" {
		out += " of " + target
	}
	return out
}

type setDefaults struct{ Weight, Reps, Minutes, Seconds, Distance string }

func suggested(x models.WorkoutExercise) (d setDefaults) {
	var from *models.GymSet
	for i := range x.Previous {
		if x.Previous[i].Kind != models.SetWarmup {
			from = &x.Previous[i]
			break
		}
	}
	for i := range x.Sets {
		if x.Sets[i].Kind != models.SetWarmup {
			from = &x.Sets[i].GymSet
		}
	}
	if from == nil {
		return d
	}
	d.Reps = deref(from.Reps)
	if from.Grams != nil {
		d.Weight = kg(int(*from.Grams))
	}
	if from.Metres != nil {
		d.Distance = km(int(*from.Metres))
	}
	if from.Seconds != nil {
		d.Minutes, d.Seconds = num(int(*from.Seconds)/60), num(int(*from.Seconds)%60)
	}
	return d
}

type muscleGroup struct {
	Muscle    string
	Exercises []db.ListExercisesRow
}

func byMuscle(list []db.ListExercisesRow, archived bool) (out []muscleGroup) {
	for _, m := range models.Muscles {
		g := muscleGroup{Muscle: m}
		for _, x := range list {
			if x.Muscle == m && (x.ArchivedAt != nil) == archived {
				g.Exercises = append(g.Exercises, x)
			}
		}
		if len(g.Exercises) > 0 {
			out = append(out, g)
		}
	}
	return out
}

func workoutFacts(w db.ListWorkoutsRow) string {
	parts := []string{plural(w.Exercises, "exercise", "exercises"), plural(w.Sets, "set", "sets")}
	if w.Volume > 0 {
		parts = append(parts, volumeText(w.Volume)+" lifted")
	}
	if w.Minutes != nil {
		parts = append(parts, duration(int64(*w.Minutes)))
	}
	return strings.Join(parts, ", ")
}

type stat struct{ Name, Value string }

func bests(measure string, b models.Best) (out []stat) {
	add := func(name, value string, known int) {
		if known > 0 {
			out = append(out, stat{name, value})
		}
	}
	switch measure {
	case models.MeasureWeightReps:
		add("Heaviest", kg(b.Grams)+" kg", b.Grams)
		add("Estimated max", kg(b.Max/100*100)+" kg", b.Max)
		add("Most reps", num(b.Reps), b.Reps)
	case models.MeasureReps:
		add("Most reps", num(b.Reps), b.Reps)
		add("Most added weight", kg(b.Grams)+" kg", b.Grams)
	case models.MeasureTime:
		add("Longest", timed(b.Seconds), b.Seconds)
	case models.MeasureDistance:
		add("Furthest", km(b.Metres)+" km", b.Metres)
		add("Longest", timed(b.Seconds), b.Seconds)
	}
	return out
}

const (
	chartWidth, chartHeight      = 360.0, 170.0
	chartLeft, chartRight        = 34.0, 40.0
	chartTop, chartBottom        = 16.0, 22.0
	chartPlotWidth               = chartWidth - chartLeft - chartRight
	chartPlotHeight              = chartHeight - chartTop - chartBottom
	maxChartPoints, maxChartDots = 60, 16
)

type chartPoint struct {
	Day   time.Time
	Value float64
}

type chartMark struct {
	X, Y, W, H, HitX, HitW string
	Title, Label           string
	Dot                    bool
}

type chartTick struct{ Y, TextY, Label string }

type chart struct {
	Name, Path string
	Ticks      []chartTick
	Marks      []chartMark
	From, To   string
	Last       string
	LastX      string
	LastY      string
}

func px(n float64) string { return strconv.FormatFloat(n, 'f', 1, 64) }

func niceStep(span float64, parts int) float64 {
	raw := span / float64(parts)
	size := math.Pow(10, math.Floor(math.Log10(raw)))
	for _, m := range []float64{1, 2, 2.5, 5, 10} {
		if m*size >= raw {
			return m * size
		}
	}
	return 10 * size
}

func ticksFor(low, step float64, count int, y func(float64) float64) (out []chartTick) {
	for i := range count + 1 {
		v := low + step*float64(i)
		out = append(out, chartTick{px(y(v)), px(y(v) + 3.5), decimal(v)})
	}
	return out
}

func lineChart(name, unit string, points []chartPoint) chart {
	points = points[max(0, len(points)-maxChartPoints):]
	c := chart{Name: name}
	if len(points) < 2 {
		return c
	}
	low, high := points[0].Value, points[0].Value
	for _, p := range points {
		low, high = min(low, p.Value), max(high, p.Value)
	}
	if high == low {
		low, high = max(0, low-1), high+1
	}
	step := niceStep(high-low, 3)
	low = math.Floor(low/step) * step
	count := int(math.Ceil((high-low)/step - 1e-9))
	top := low + step*float64(count)
	first, last := points[0].Day, points[len(points)-1].Day
	span := max(1, last.Sub(first).Hours())
	y := func(v float64) float64 { return chartTop + chartPlotHeight*(1-(v-low)/(top-low)) }
	xs := make([]float64, len(points))
	for i, p := range points {
		xs[i] = chartLeft + 8 + (chartPlotWidth-8)*p.Day.Sub(first).Hours()/span
	}
	var path strings.Builder
	for i, p := range points {
		verb := "L"
		if i == 0 {
			verb = "M"
		}
		path.WriteString(verb + px(xs[i]) + " " + px(y(p.Value)))
		left, right := chartLeft, chartWidth-chartRight+8
		if i > 0 {
			left = (xs[i-1] + xs[i]) / 2
		}
		if i < len(points)-1 {
			right = (xs[i] + xs[i+1]) / 2
		}
		c.Marks = append(c.Marks, chartMark{X: px(xs[i]), Y: px(y(p.Value)), HitX: px(left), HitW: px(max(0, right-left)),
			Title: shortDay(p.Day) + ": " + decimal(p.Value) + unit, Dot: len(points) <= maxChartDots || i == len(points)-1})
	}
	end := points[len(points)-1]
	c.Path, c.Ticks = path.String(), ticksFor(low, step, count, y)
	c.From, c.To = shortDay(first), shortDay(last)
	c.Last, c.LastX, c.LastY = decimal(end.Value), px(xs[len(xs)-1]+8), px(y(end.Value)+3.5)
	return c
}

type bar struct {
	Value        float64
	Title, Label string
}

func barChart(name, from, to string, bars []bar) chart {
	c := chart{Name: name, From: from, To: to}
	high := 0.0
	for _, b := range bars {
		high = max(high, b.Value)
	}
	if high == 0 {
		return c
	}
	step := max(1, niceStep(high, 3))
	count := int(math.Ceil(high/step - 1e-9))
	top := step * float64(count)
	y := func(v float64) float64 { return chartTop + chartPlotHeight*(1-v/top) }
	band := (chartWidth - chartLeft) / float64(len(bars))
	for i, b := range bars {
		x := chartLeft + band*float64(i)
		width := min(16, band-4)
		m := chartMark{HitX: px(x), HitW: px(band), X: px(x + band/2), Y: px(y(b.Value) - 5), Title: b.Title}
		if b.Value > 0 {
			left, right, up, down := x+(band-width)/2, x+(band+width)/2, y(b.Value), y(0)
			r := min(4, down-up)
			m.H = fmt.Sprintf("M%s %sV%sQ%s %s %s %sH%sQ%s %s %s %sV%sZ", px(left), px(down), px(up+r), px(left), px(up), px(left+r), px(up),
				px(right-r), px(right), px(up), px(right), px(up+r), px(down))
			if i == len(bars)-1 {
				m.Label = b.Label
			}
		}
		c.Marks = append(c.Marks, m)
	}
	c.Ticks = ticksFor(0, step, count, y)
	return c
}

func weekBars(weeks []models.GymWeek) chart {
	bars := make([]bar, len(weeks))
	for i, w := range weeks {
		bars[i] = bar{Value: float64(w.Sets), Label: num(w.Sets),
			Title: "Week of " + shortDay(w.Start) + ": " + plural(int64(w.Sets), "set", "sets") + ", " + plural(int64(w.Workouts), "workout", "workouts")}
	}
	return barChart("Sets each week", weeks[0].Start.Format("2 Jan"), "This week", bars)
}

func exerciseCharts(measure string, sessions []models.GymSession) (out []chart) {
	add := func(name, unit string, value func(models.Best) float64) {
		var points []chartPoint
		for _, s := range sessions {
			if v := value(s.Best); v > 0 {
				points = append(points, chartPoint{s.Day, v})
			}
		}
		if c := lineChart(name, unit, points); c.Path != "" {
			out = append(out, c)
		}
	}
	switch measure {
	case models.MeasureWeightReps:
		add("Heaviest set, kg", " kg", func(b models.Best) float64 { return float64(b.Grams) / 1000 })
		add("Estimated max, kg", " kg", func(b models.Best) float64 { return math.Round(float64(b.Max)/100) / 10 })
	case models.MeasureReps:
		add("Most reps in a set", " reps", func(b models.Best) float64 { return float64(b.Reps) })
	case models.MeasureTime:
		add("Longest set, minutes", " min", func(b models.Best) float64 { return float64(b.Seconds) / 60 })
	case models.MeasureDistance:
		add("Furthest, km", " km", func(b models.Best) float64 { return float64(b.Metres) / 1000 })
	}
	return out
}

func weightChart(list []db.ListBodyWeightsRow) chart {
	points := make([]chartPoint, len(list))
	for i, w := range list {
		points[i] = chartPoint{w.Day, float64(w.Grams) / 1000}
	}
	return lineChart("Body weight, kg", " kg", points)
}

type muscleBar struct {
	Name  string
	Sets  int
	Width string
}

func muscleBars(sets map[string]int) (out []muscleBar) {
	most := 0
	for _, n := range sets {
		most = max(most, n)
	}
	for _, m := range models.Muscles {
		if n := sets[m]; n > 0 {
			out = append(out, muscleBar{label(m), n, px(100 * float64(n) / float64(most))})
		}
	}
	return out
}
