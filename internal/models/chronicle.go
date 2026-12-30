package models

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/Darlene-13/arete/internal/civil"
	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/postgres"
	"github.com/Darlene-13/arete/internal/postgres/db"
)

var RatingDimensions = []string{"productivity", "learning", "discipline", "wellbeing", "relationships", "satisfaction"}

type ChronicleModel struct{ store *postgres.Store }

func NewChronicleModel(store *postgres.Store) *ChronicleModel { return &ChronicleModel{store} }

type Activity struct {
	Total   int64
	Sources map[string]int64
}

func (s *ChronicleModel) Activity(ctx context.Context, userID uuid.UUID, from, to time.Time) (map[time.Time]Activity, error) {
	rows, err := s.store.ActivityByDay(ctx, db.ActivityByDayParams{UserID: userID, FromDay: from, ToDay: to})
	if err != nil {
		return nil, err
	}
	out := map[time.Time]Activity{}
	for _, r := range rows {
		a := out[r.Day]
		if a.Sources == nil {
			a.Sources = map[string]int64{}
		}
		a.Sources[r.Source] += r.Total
		a.Total += r.Total
		out[r.Day] = a
	}
	return out, nil
}

type ChronicleDay struct {
	Journal []db.ListJournalEntriesRow
	Events  []db.ListEventsRow
	Tasks   []db.DayTasksRow
	Habits  []db.DayHabitsRow
	Reading []db.DayReadingRow
	Study   []db.DayStudyRow
	Gym     []db.ListWorkoutsRow
	Ratings map[string]int16
}

func (d ChronicleDay) Empty() bool {
	return len(d.Journal)+len(d.Events)+len(d.Tasks)+len(d.Habits)+len(d.Reading)+len(d.Study)+len(d.Gym) == 0
}

func (s *ChronicleModel) Day(ctx context.Context, u Owner, day time.Time) (ChronicleDay, error) {
	next := day.AddDate(0, 0, 1)
	start, end := u.Bounds(day)
	out := ChronicleDay{Ratings: map[string]int16{}}
	var errs [8]error
	out.Journal, errs[0] = s.store.ListJournalEntries(ctx, db.ListJournalEntriesParams{UserID: u.ID, FromDay: &day, ToDay: &next, RowLimit: 100})
	out.Events, errs[1] = s.Events(ctx, u.ID, day, next)
	out.Tasks, errs[2] = s.store.DayTasks(ctx, db.DayTasksParams{UserID: u.ID, DayStart: start, DayEnd: end})
	out.Habits, errs[3] = s.store.DayHabits(ctx, db.DayHabitsParams{UserID: u.ID, Day: day})
	out.Reading, errs[4] = s.store.DayReading(ctx, db.DayReadingParams{UserID: u.ID, Day: day})
	out.Study, errs[5] = s.store.DayStudy(ctx, db.DayStudyParams{UserID: u.ID, Day: day})
	out.Gym, errs[7] = s.store.ListWorkouts(ctx, db.ListWorkoutsParams{UserID: u.ID, Day: &day, PageSize: 20})
	ratings, err := s.store.ListDayRatings(ctx, db.ListDayRatingsParams{UserID: u.ID, Day: day})
	errs[6] = err
	for _, r := range ratings {
		out.Ratings[r.Dimension] = r.Score
	}
	return out, errors.Join(errs[:]...)
}

func (s *ChronicleModel) Rate(ctx context.Context, u Owner, day time.Time, scores map[string]int) error {
	if day.After(u.Today()) {
		return fault.Invalid{"day": "That day has not happened yet."}
	}
	for d, score := range scores {
		if !slices.Contains(RatingDimensions, d) || score < 0 || score > 5 {
			return fault.Invalid{"rating": "Ratings run from 1 to 5."}
		}
	}
	return s.store.InTx(ctx, func(q *db.Queries) error {
		for d, score := range scores {
			var err error
			if score == 0 {
				err = q.ClearDayRating(ctx, db.ClearDayRatingParams{UserID: u.ID, Day: day, Dimension: d})
			} else {
				err = q.SetDayRating(ctx, db.SetDayRatingParams{UserID: u.ID, Day: day, Dimension: d, Score: int16(score)})
			}
			if err != nil {
				return err
			}
		}
		return nil
	})
}

const longestOvernight = 12 * time.Hour

type EventInput struct {
	ID       uuid.UUID
	Title    string
	Day      time.Time
	From, To string
	Details  string
	Version  int32
}

func (in *EventInput) prepare() (d EntityDraft, starts, ends *time.Time, err error) {
	in.Title = strings.TrimSpace(in.Title)
	d = EntityDraft{ID: in.ID, Kind: KindEvent, Title: in.Title, Body: in.Details}
	v := fault.Invalid{}
	d.Check(v, true)
	v.Add(in.Day.IsZero(), "day", "Choose a date.")
	at := func(field, clock string) *time.Time {
		if clock == "" {
			return nil
		}
		t, err := time.Parse("15:04", clock)
		if err != nil {
			v[field] = "Enter a time such as 14:30."
			return nil
		}
		y, m, day := in.Day.Date()
		x := time.Date(y, m, day, t.Hour(), t.Minute(), 0, 0, time.UTC)
		return &x
	}
	starts, ends = at("from", in.From), at("to", in.To)
	v.Add(ends != nil && starts == nil, "from", "Add a start time as well.")
	if starts != nil && ends != nil && ends.Before(*starts) {
		if next := ends.AddDate(0, 0, 1); next.Sub(*starts) <= longestOvernight {
			ends = &next
		}
	}
	v.Add(ends != nil && starts != nil && ends.Before(*starts), "to", "The end is before the start.")
	return d, starts, ends, v.Err()
}

func (s *ChronicleModel) CreateEvent(ctx context.Context, u Owner, in EventInput) (uuid.UUID, error) {
	in.ID = uuid.NewV7()
	d, starts, ends, err := in.prepare()
	if err != nil {
		return in.ID, err
	}
	return in.ID, s.store.InTx(ctx, func(q *db.Queries) error {
		if err := CreateEntity(ctx, q, u.ID, d); err != nil {
			return err
		}
		return q.InsertEvent(ctx, db.InsertEventParams{ID: in.ID, Day: in.Day, StartsAt: starts, EndsAt: ends, Details: in.Details})
	})
}

func (s *ChronicleModel) UpdateEvent(ctx context.Context, u Owner, in EventInput) error {
	d, starts, ends, err := in.prepare()
	if err != nil {
		return err
	}
	return s.store.InTx(ctx, func(q *db.Queries) error {
		if _, err := UpdateEntity(ctx, q, u.ID, d, in.Version); err != nil {
			return err
		}
		return q.UpdateEvent(ctx, db.UpdateEventParams{ID: in.ID, Day: in.Day, StartsAt: starts, EndsAt: ends, Details: in.Details})
	})
}

func (s *ChronicleModel) Event(ctx context.Context, userID, id uuid.UUID) (db.GetEventRow, error) {
	e, err := s.store.GetEvent(ctx, db.GetEventParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return e, fault.ErrNotFound
	}
	return e, err
}

func (s *ChronicleModel) Events(ctx context.Context, userID uuid.UUID, from, to time.Time) ([]db.ListEventsRow, error) {
	return s.store.ListEvents(ctx, db.ListEventsParams{UserID: userID, FromDay: from, ToDay: to})
}

func Weeks(month time.Time) [][]time.Time {
	first := civil.MonthStart(month)
	d := first.AddDate(0, 0, -(int(first.Weekday())+6)%7)
	var weeks [][]time.Time
	for next := first.AddDate(0, 1, 0); d.Before(next); {
		week := make([]time.Time, 7)
		for i := range week {
			week[i], d = d, d.AddDate(0, 0, 1)
		}
		weeks = append(weeks, week)
	}
	return weeks
}
