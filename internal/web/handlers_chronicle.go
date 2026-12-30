package web

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Darlene-13/arete/internal/chronicle"
	"github.com/Darlene-13/arete/internal/civil"
	"github.com/Darlene-13/arete/internal/database/db"
	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/web/views"
)

func (a *App) chronicleMonth(c *gin.Context) error {
	ctx, u := c.Request.Context(), user(c)
	d := views.MonthData{Today: u.Today(), Events: map[time.Time][]db.ListEventsRow{}}
	d.Month = civil.MonthStart(d.Today)
	if m, err := time.Parse("2006-01", c.Query("month")); err == nil && m.Year() >= 1000 {
		d.Month = m
	}
	weeks := chronicle.Weeks(d.Month)
	from, to := weeks[0][0], weeks[len(weeks)-1][6].AddDate(0, 0, 1)
	var err error
	if d.Activity, err = a.chronicle.Activity(ctx, u.ID, from, to); err != nil {
		return err
	}
	events, err := a.chronicle.Events(ctx, u.ID, from, to)
	if err != nil {
		return err
	}
	for _, e := range events {
		d.Events[e.Day] = append(d.Events[e.Day], e)
	}
	return a.show(c, d.Month.Format("January 2006"), "chronicle", views.ChronicleMonth(d))
}

func (a *App) chronicleYear(c *gin.Context) error {
	year, err := strconv.Atoi(c.Param("year"))
	if err != nil || year < 1000 || year > 9998 {
		return fault.NotFound
	}
	source := c.Query("source")
	if source != "" && !views.KnownSource(source) {
		return fault.NotFound
	}
	activity, err := a.chronicle.Activity(c.Request.Context(), user(c).ID, civil.Date(year, 1, 1), civil.Date(year+1, 1, 1))
	if err != nil {
		return err
	}
	return a.show(c, strconv.Itoa(year), "chronicle", views.ChronicleYear(views.YearData{Year: year, Today: user(c).Today(), Source: source, Activity: activity}))
}

func dayPath(d time.Time) string { return "/chronicle/day/" + d.Format(civil.Layout) }

func dayParam(c *gin.Context) (time.Time, error) {
	d, err := civil.Parse(c.Param("day"))
	if err != nil || d.Year() < 1000 {
		return d, fault.NotFound
	}
	return d, nil
}

func (a *App) chronicleDay(c *gin.Context) error {
	day, err := dayParam(c)
	if err != nil {
		return err
	}
	d, err := a.chronicle.Day(c.Request.Context(), user(c), day)
	if err != nil {
		return err
	}
	return a.show(c, day.Format("2 January 2006"), "chronicle", views.ChronicleDay(user(c), day, user(c).Today(), d))
}

func (a *App) chronicleRate(c *gin.Context) error {
	day, err := dayParam(c)
	if err != nil {
		return err
	}
	f := newForm(c)
	scores := map[string]int{}
	for _, dim := range chronicle.Dimensions {
		if _, sent := c.GetPostForm(dim); sent {
			scores[dim] = f.integer(dim)
		}
	}
	if err := f.bad.Err(); err != nil {
		return err
	}
	if err := a.chronicle.Rate(c.Request.Context(), user(c), day, scores); err != nil {
		return err
	}
	return a.goTo(c, dayPath(day), "Ratings saved.")
}

func (a *App) eventNew(c *gin.Context) error {
	in := chronicle.EventInput{Day: user(c).Today()}
	if d, err := civil.Parse(c.Query("day")); err == nil {
		in.Day = d
	}
	return a.show(c, "New event", "chronicle", views.EventEditor(views.EventForm{Action: "/chronicle/events", Cancel: dayPath(in.Day), In: in}))
}

func (a *App) saveEvent(c *gin.Context, f *form, in chronicle.EventInput, action string, save func() error) error {
	err := f.bad.Err()
	if err == nil {
		err = save()
	}
	if status, alert, invalid := a.retry(c, err, in.ID, &in.Version); status != 0 {
		if in.Day.IsZero() {
			in.Day = user(c).Today()
		}
		view := views.EventForm{Action: action, Cancel: dayPath(in.Day), In: in, Errors: invalid, Alert: alert}
		if in.Version > 0 {
			linked, err := a.entities.Linked(c.Request.Context(), user(c).ID, in.ID)
			if err != nil {
				return err
			}
			view.Linked = linked
		}
		return a.showStatus(c, status, "Event", "chronicle", views.EventEditor(view))
	}
	if err != nil {
		return err
	}
	return a.goTo(c, dayPath(in.Day), "Event saved.")
}

func eventInput(f *form) chronicle.EventInput {
	return chronicle.EventInput{Title: f.text("title"), Day: f.mustDay("day"), From: f.text("from"), To: f.text("to"), Details: f.text("details"), Version: f.version()}
}

func (a *App) eventCreate(c *gin.Context) error {
	f := newForm(c)
	in := eventInput(f)
	return a.saveEvent(c, f, in, "/chronicle/events", func() error {
		_, err := a.chronicle.CreateEvent(c.Request.Context(), user(c), in)
		return err
	})
}

func (a *App) eventEdit(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	u := user(c)
	e, err := a.chronicle.Event(c.Request.Context(), u.ID, id)
	if err != nil {
		return err
	}
	linked, err := a.entities.Linked(c.Request.Context(), u.ID, id)
	if err != nil {
		return err
	}
	in := chronicle.EventInput{ID: id, Title: e.Title, Day: e.Day, Details: e.Details, Version: e.Version}
	if e.StartsAt != nil {
		in.From = e.StartsAt.Format("15:04")
	}
	if e.EndsAt != nil {
		in.To = e.EndsAt.Format("15:04")
	}
	return a.show(c, e.Title, "chronicle", views.EventEditor(views.EventForm{Action: "/chronicle/events/" + id.String(),
		Cancel: dayPath(e.Day), In: in, Linked: linked}))
}

func (a *App) eventUpdate(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	f := newForm(c)
	in := eventInput(f)
	in.ID = id
	return a.saveEvent(c, f, in, "/chronicle/events/"+id.String(), func() error { return a.chronicle.UpdateEvent(c.Request.Context(), user(c), in) })
}
