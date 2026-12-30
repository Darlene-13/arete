package civil

import "time"

const Layout = "2006-01-02"

func Parse(s string) (time.Time, error) { return time.Parse(Layout, s) }

func Date(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

func Of(t time.Time, loc *time.Location, startsAt int) time.Time {
	l := t.In(loc)
	d := Date(l.Date())
	if l.Hour() < startsAt {
		d = d.AddDate(0, 0, -1)
	}
	return d
}

func Bounds(day time.Time, loc *time.Location, startsAt int) (start, end time.Time) {
	return first(day, loc, startsAt), first(day.AddDate(0, 0, 1), loc, startsAt)
}

func first(day time.Time, loc *time.Location, startsAt int) time.Time {
	const step = 30 * time.Minute
	y, m, d := day.Date()
	t := time.Date(y, m, d, startsAt, 0, 0, 0, loc)
	for Of(t, loc, startsAt).Before(day) {
		t = t.Add(step)
	}
	for !Of(t.Add(-step), loc, startsAt).Before(day) {
		t = t.Add(-step)
	}
	return t
}

func MonthStart(d time.Time) time.Time { return Date(d.Year(), d.Month(), 1) }
