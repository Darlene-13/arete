package models

import (
	"context"
	"time"
	"uuid"

	"github.com/Darlene-13/arete/internal/postgres/db"
)

const JournalStoic = "stoic"

var stoicThemes = [12]string{"Clarity", "Passions and emotions", "Awareness", "Unbiased thought", "Right action", "Problem solving",
	"Duty", "Pragmatism", "Fortitude and resilience", "Virtue and kindness", "Acceptance", "Meditation on mortality"}

var stoicQuestions = [7]string{
	"What would you do differently today if you believed this?",
	"Which part of what’s on your mind is yours to control?",
	"Where did you see this in your own life this week?",
	"What part of this do you disagree with, and why?",
	"What is one small thing you can do about this before tonight?",
	"Who do you know who lives like this?",
	"Looking back at the week, which page stayed with you?",
}

func StoicTheme(m time.Month) string { return stoicThemes[m-1] }

func StoicQuestion(day time.Time) string { return stoicQuestions[(int(day.Weekday())+6)%7] }

type StoicEntry = db.ListStoicEntriesRow

type StoicYear struct {
	Today   *StoicEntry
	Days    map[time.Time]StoicEntry
	Latest  []StoicEntry
	Earlier []StoicEntry
}

func (s *JournalModel) Stoic(ctx context.Context, userID uuid.UUID, year int, today time.Time) (StoicYear, error) {
	rows, err := s.store.ListStoicEntries(ctx, userID)
	out := StoicYear{Days: map[time.Time]StoicEntry{}}
	for _, r := range rows {
		if r.Day.Year() == year {
			out.Days[r.Day] = r
			if len(out.Latest) < 5 {
				out.Latest = append(out.Latest, r)
			}
		}
		switch {
		case r.Day.Equal(today):
			out.Today = &r
		case r.Day.Before(today) && r.Day.Month() == today.Month() && r.Day.Day() == today.Day():
			out.Earlier = append(out.Earlier, r)
		}
	}
	return out, err
}

func (s *JournalModel) StoicOn(ctx context.Context, userID uuid.UUID, day time.Time) (*db.ListJournalEntriesRow, error) {
	kind, next := JournalStoic, day.AddDate(0, 0, 1)
	rows, err := s.store.ListJournalEntries(ctx, db.ListJournalEntriesParams{UserID: userID, EntryType: &kind, FromDay: &day, ToDay: &next, RowLimit: 1})
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return &rows[0], nil
}
