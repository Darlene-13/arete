package handlers

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Darlene-13/arete/internal/civil"
	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/middleware"
	"github.com/Darlene-13/arete/internal/models"
	"github.com/Darlene-13/arete/internal/postgres/db"
	"github.com/Darlene-13/arete/internal/templates"
)

func (h *Handlers) ChronicleMonthHandler(c *gin.Context) error {
	ctx, u := c.Request.Context(), middleware.Owner(c)
	d := templates.MonthData{Today: u.Today(), Events: map[time.Time][]db.ListEventsRow{}}
	d.Month = civil.MonthStart(d.Today)
	if m, err := time.Parse("2006-01", c.Query("month")); err == nil && m.Year() >= 1000 {
		d.Month = m
	}
	weeks := models.Weeks(d.Month)
	from, to := weeks[0][0], weeks[len(weeks)-1][6].AddDate(0, 0, 1)
	var err error
	if d.Activity, err = h.chronicle.Activity(ctx, u.ID, from, to); err != nil {
		return err
	}
	events, err := h.chronicle.Events(ctx, u.ID, from, to)
	if err != nil {
		return err
	}
	for _, e := range events {
		d.Events[e.Day] = append(d.Events[e.Day], e)
	}
	return h.show(c, d.Month.Format("January 2006"), "chronicle", templates.ChronicleMonth(d))
}

func (h *Handlers) ChronicleYearHandler(c *gin.Context) error {
	year, err := strconv.Atoi(c.Param("year"))
	if err != nil || year < 1000 || year > 9998 {
		return fault.ErrNotFound
	}
	source := c.Query("source")
	if source != "" && !templates.KnownSource(source) {
		return fault.ErrNotFound
	}
	activity, err := h.chronicle.Activity(c.Request.Context(), middleware.Owner(c).ID, civil.Date(year, 1, 1), civil.Date(year+1, 1, 1))
	if err != nil {
		return err
	}
	return h.show(c, strconv.Itoa(year), "chronicle", templates.ChronicleYear(templates.YearData{Year: year, Today: middleware.Owner(c).Today(), Source: source, Activity: activity}))
}

func dayPath(d time.Time) string { return "/chronicle/day/" + d.Format(civil.Layout) }

func dayParam(c *gin.Context) (time.Time, error) {
	d, err := civil.Parse(c.Param("day"))
	if err != nil || d.Year() < 1000 {
		return d, fault.ErrNotFound
	}
	return d, nil
}

func (h *Handlers) ChronicleDayHandler(c *gin.Context) error {
	day, err := dayParam(c)
	if err != nil {
		return err
	}
	d, err := h.chronicle.Day(c.Request.Context(), middleware.Owner(c), day)
	if err != nil {
		return err
	}
	return h.show(c, day.Format("2 January 2006"), "chronicle", templates.ChronicleDay(middleware.Owner(c), day, middleware.Owner(c).Today(), d))
}

func (h *Handlers) ChronicleRateHandler(c *gin.Context) error {
	day, err := dayParam(c)
	if err != nil {
		return err
	}
	f := newForm(c)
	scores := map[string]int{}
	for _, dim := range models.RatingDimensions {
		if _, sent := c.GetPostForm(dim); sent {
			scores[dim] = f.integer(dim)
		}
	}
	if err := f.bad.Err(); err != nil {
		return err
	}
	if err := h.chronicle.Rate(c.Request.Context(), middleware.Owner(c), day, scores); err != nil {
		return err
	}
	return h.goTo(c, dayPath(day), "Ratings saved.")
}

func (h *Handlers) EventNewHandler(c *gin.Context) error {
	in := models.EventInput{Day: middleware.Owner(c).Today()}
	if d, err := civil.Parse(c.Query("day")); err == nil {
		in.Day = d
	}
	return h.show(c, "New event", "chronicle", templates.EventEditor(templates.EventForm{Action: "/chronicle/events", Cancel: dayPath(in.Day), In: in}))
}

func (h *Handlers) saveEvent(c *gin.Context, f *form, in models.EventInput, action string, save func() error) error {
	err := f.bad.Err()
	if err == nil {
		err = save()
	}
	if status, alert, invalid := h.retry(c, err, in.ID, &in.Version); status != 0 {
		if in.Day.IsZero() {
			in.Day = middleware.Owner(c).Today()
		}
		view := templates.EventForm{Action: action, Cancel: dayPath(in.Day), In: in, Errors: invalid, Alert: alert}
		if in.Version > 0 {
			linked, err := h.entities.Linked(c.Request.Context(), middleware.Owner(c).ID, in.ID)
			if err != nil {
				return err
			}
			view.Linked = linked
		}
		return h.showStatus(c, status, "Event", "chronicle", templates.EventEditor(view))
	}
	if err != nil {
		return err
	}
	return h.goTo(c, dayPath(in.Day), "Event saved.")
}

func eventInput(f *form) models.EventInput {
	return models.EventInput{Title: f.text("title"), Day: f.mustDay("day"), From: f.text("from"), To: f.text("to"), Details: f.text("details"), Version: f.version()}
}

func (h *Handlers) EventCreateHandler(c *gin.Context) error {
	f := newForm(c)
	in := eventInput(f)
	return h.saveEvent(c, f, in, "/chronicle/events", func() error {
		_, err := h.chronicle.CreateEvent(c.Request.Context(), middleware.Owner(c), in)
		return err
	})
}

func (h *Handlers) EventEditHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	u := middleware.Owner(c)
	e, err := h.chronicle.Event(c.Request.Context(), u.ID, id)
	if err != nil {
		return err
	}
	linked, err := h.entities.Linked(c.Request.Context(), u.ID, id)
	if err != nil {
		return err
	}
	in := models.EventInput{ID: id, Title: e.Title, Day: e.Day, Details: e.Details, Version: e.Version}
	if e.StartsAt != nil {
		in.From = e.StartsAt.Format("15:04")
	}
	if e.EndsAt != nil {
		in.To = e.EndsAt.Format("15:04")
	}
	return h.show(c, e.Title, "chronicle", templates.EventEditor(templates.EventForm{Action: "/chronicle/events/" + id.String(),
		Cancel: dayPath(e.Day), In: in, Linked: linked}))
}

func (h *Handlers) EventUpdateHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	f := newForm(c)
	in := eventInput(f)
	in.ID = id
	return h.saveEvent(c, f, in, "/chronicle/events/"+id.String(), func() error { return h.chronicle.UpdateEvent(c.Request.Context(), middleware.Owner(c), in) })
}
