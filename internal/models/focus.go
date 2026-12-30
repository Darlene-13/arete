package models

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/postgres"
	"github.com/Darlene-13/arete/internal/postgres/db"
)

const (
	minFocusSeconds = 60
	maxFocusSeconds = 4 * 60 * 60
	focusChartDays  = 14
	focusLabelDays  = 30
)

type FocusModel struct{ store *postgres.Store }

func NewFocusModel(store *postgres.Store) *FocusModel { return &FocusModel{store: store} }

type FocusInput struct {
	ID      uuid.UUID
	TaskID  *uuid.UUID
	Label   string
	Started time.Time
	Seconds int
}

func (s *FocusModel) Save(ctx context.Context, u Owner, in FocusInput) error {
	in.Label = strings.Join(strings.Fields(in.Label), " ")
	v := fault.Invalid{}
	v.Add(in.Seconds < minFocusSeconds || in.Seconds > maxFocusSeconds, "seconds", "A focus session lasts between one minute and four hours.")
	v.Add(utf8.RuneCountInString(in.Label) > 200, "label", "Keep what you’re focusing on under 200 characters.")
	v.Add(in.Started.Year() < 2000 || in.Started.After(time.Now().Add(5*time.Minute)), "started", "That start time isn’t right. Check the clock on this device.")
	if err := v.Err(); err != nil {
		return err
	}
	return s.store.SaveFocusSession(ctx, db.SaveFocusSessionParams{ID: in.ID, UserID: u.ID, TaskID: in.TaskID, Label: in.Label,
		Day: u.DayOf(in.Started), StartedAt: in.Started, Seconds: int32(in.Seconds)})
}

func (s *FocusModel) Today(ctx context.Context, u Owner) (int, error) {
	n, err := s.store.FocusSecondsOn(ctx, db.FocusSecondsOnParams{UserID: u.ID, Day: u.Today()})
	return int(n), err
}

func (s *FocusModel) Delete(ctx context.Context, userID, id uuid.UUID) error {
	return fault.Affected(s.store.DeleteFocusSession(ctx, db.DeleteFocusSessionParams{ID: id, UserID: userID}))
}

type FocusDay struct {
	Day               time.Time
	Seconds, Sessions int
}

type FocusRecord struct {
	Today, Week  int
	Streak       int
	Best         FocusDay
	Days         []FocusDay
	Labels       []db.ListFocusLabelsRow
	Recent       []db.ListFocusSessionsRow
	SessionsWeek int
}

func (s *FocusModel) Record(ctx context.Context, u Owner) (FocusRecord, error) {
	today := u.Today()
	rows, err := s.store.ListFocusDays(ctx, db.ListFocusDaysParams{UserID: u.ID, Day: today.AddDate(-1, 0, 0)})
	if err != nil {
		return FocusRecord{}, err
	}
	days := map[time.Time]FocusDay{}
	for _, r := range rows {
		days[r.Day] = FocusDay{r.Day, int(r.Seconds), int(r.Sessions)}
	}
	out := summariseFocus(days, today)
	if out.Labels, err = s.store.ListFocusLabels(ctx, db.ListFocusLabelsParams{UserID: u.ID, Day: today.AddDate(0, 0, 1-focusLabelDays)}); err != nil {
		return out, err
	}
	out.Recent, err = s.store.ListFocusSessions(ctx, u.ID)
	return out, err
}

func summariseFocus(days map[time.Time]FocusDay, today time.Time) FocusRecord {
	out := FocusRecord{Today: days[today].Seconds}
	monday := WeekStart(today)
	for day, d := range days {
		if !day.Before(monday) && !day.After(today) {
			out.Week += d.Seconds
			out.SessionsWeek += d.Sessions
		}
		if d.Seconds > out.Best.Seconds || (d.Seconds == out.Best.Seconds && d.Day.After(out.Best.Day)) {
			out.Best = d
		}
	}
	last := today
	if days[today].Seconds == 0 {
		last = today.AddDate(0, 0, -1)
	}
	for days[last.AddDate(0, 0, -out.Streak)].Seconds > 0 {
		out.Streak++
	}
	for i := focusChartDays - 1; i >= 0; i-- {
		day := today.AddDate(0, 0, -i)
		out.Days = append(out.Days, FocusDay{day, days[day].Seconds, days[day].Sessions})
	}
	return out
}
