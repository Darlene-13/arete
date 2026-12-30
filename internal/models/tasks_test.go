package models

import (
	"context"
	"testing"
	"time"

	"github.com/Darlene-13/arete/internal/civil"
	"github.com/Darlene-13/arete/internal/testsupport"
)

func TestQuickTask(t *testing.T) {
	t.Parallel()
	today := civil.Date(2026, 12, 30)
	for text, want := range map[string]struct {
		title, due, category, repeats string
		minute                        int
		starred                       bool
	}{
		"Buy milk":                              {title: "Buy milk", minute: -1},
		"Call the bank tomorrow 10am #personal": {"Call the bank", "2026-12-31", "personal", "", 600, false},
		"Call mum at 5:30 pm on friday !":       {"Call mum", "2027-01-01", "", "", 1050, true},
		"Send report by 5 jan #Work":            {"Send report", "2027-01-05", "Work", "", -1, false},
		"Laundry every sunday":                  {"Laundry", "2027-01-03", "", "weekly", -1, false},
		"Stretch every day 07:00":               {"Stretch", "2026-12-30", "", "daily", 420, false},
		"Pay rent every month 1 january":        {"Pay rent", "2027-01-01", "", "monthly", -1, false},
		"Read chapter 7":                        {title: "Read chapter 7", minute: -1},
		"Plan next Monday":                      {title: "Plan next Monday", minute: -1},
		"Today":                                 {title: "Today", minute: -1},
		"Watch The Day After Tomorrow with Amy": {title: "Watch The Day After Tomorrow with Amy", minute: -1},
		"Fix issue #42":                         {title: "Fix issue #42", minute: -1},
		"Renew passport in 2 weeks":             {"Renew passport", "2027-01-13", "", "", -1, false},
		"Celebrate leap day 29 february":        {"Celebrate leap day", "2028-02-29", "", "", -1, false},
		"#work":                                 {title: "#work", minute: -1},
	} {
		got := ParseQuickTask(text, today)
		due, minute := "", -1
		if got.Due != nil {
			due = got.Due.Format(civil.Layout)
		}
		if got.Minute != nil {
			minute = int(*got.Minute)
		}
		if got.Title != want.title || due != want.due || got.Category != want.category || got.Repeats != want.repeats || minute != want.minute || got.Starred != want.starred {
			t.Errorf("%q: got %q %s %q %q %d %v", text, got.Title, due, got.Category, got.Repeats, minute, got.Starred)
		}
	}
}

func TestNextRepeat(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		repeats    string
		due, today time.Time
		monthDay   int
		want       string
	}{
		{"daily", civil.Date(2026, 12, 30), civil.Date(2026, 12, 30), 0, "2026-12-31"},
		{"daily", civil.Date(2026, 12, 1), civil.Date(2026, 12, 30), 0, "2026-12-31"},
		{"weekdays", civil.Date(2027, 1, 1), civil.Date(2027, 1, 1), 0, "2027-01-04"},
		{"weekly", civil.Date(2026, 12, 2), civil.Date(2026, 12, 30), 0, "2027-01-06"},
		{"weekly", civil.Date(2027, 1, 4), civil.Date(2026, 12, 30), 0, "2027-01-11"},
		{"monthly", civil.Date(2027, 1, 31), civil.Date(2027, 1, 31), 31, "2027-02-28"},
		{"monthly", civil.Date(2027, 2, 28), civil.Date(2027, 2, 28), 31, "2027-03-31"},
	} {
		if got := NextRepeat(c.repeats, c.due, c.today, c.monthDay).Format(civil.Layout); got != c.want {
			t.Errorf("%s from %s: got %s, want %s", c.repeats, c.due.Format(civil.Layout), got, c.want)
		}
	}
}

func TestFinishingAndUndoingARepeatingTask(t *testing.T) {
	t.Parallel()
	store, ctx := testsupport.Open(t), context.Background()
	u, err := NewOwnerModel(store).Current(ctx)
	if err != nil {
		t.Fatal(err)
	}
	s, today := NewGoalModel(store), u.Today()
	if _, err := s.AddTask(ctx, u, TaskInput{Title: "Water plants", Repeats: "daily", Category: "Home"}); err != nil {
		t.Fatal(err)
	}
	open := func(want int) []Task {
		t.Helper()
		list, err := s.OpenTasks(ctx, u.ID, nil, nil)
		if err != nil || len(list) != want {
			t.Fatalf("%d open tasks, want %d: %v", len(list), want, err)
		}
		return list
	}
	first := open(1)[0]
	if !first.DueDay.Equal(today) || *first.Category != "Home" {
		t.Fatalf("%+v", first)
	}
	for range 2 {
		if _, err := s.FinishTask(ctx, u, first.ID); err != nil {
			t.Fatal(err)
		}
	}
	next := open(1)[0]
	if next.ID == first.ID || !next.DueDay.Equal(today.AddDate(0, 0, 1)) || *next.Category != "Home" {
		t.Fatalf("%+v", next)
	}
	if err := s.ReopenTask(ctx, u.ID, first.ID); err != nil {
		t.Fatal(err)
	}
	if open(1)[0].ID != first.ID {
		t.Fatal("undoing left the next one behind")
	}
}
