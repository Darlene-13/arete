package models

import (
	"testing"

	"github.com/Darlene-13/arete/internal/civil"
)

func TestWorkDoneDay(t *testing.T) {
	t.Parallel()
	monday, tuesday, wednesday := civil.Date(2026, 12, 28), civil.Date(2026, 12, 29), civil.Date(2026, 12, 30)
	if got := workDoneDay(WorkInput{Day: monday}, nil, wednesday); got != nil {
		t.Fatal("pending work has no finish day", got)
	}
	if got := workDoneDay(WorkInput{Day: monday, Done: true}, nil, wednesday); !got.Equal(monday) {
		t.Fatal("work logged as done was finished that day", got)
	}
	if got := workDoneDay(WorkInput{Day: monday, Done: true}, &WorkItem{Day: monday}, wednesday); !got.Equal(wednesday) {
		t.Fatal("pending work is finished today", got)
	}
	if got := workDoneDay(WorkInput{Day: monday, Done: true}, &WorkItem{Day: monday, DoneDay: &tuesday}, wednesday); !got.Equal(tuesday) {
		t.Fatal("an edit should keep the finish day", got)
	}
	if got := workDoneDay(WorkInput{Day: monday, Done: true}, &WorkItem{Day: tuesday, DoneDay: &tuesday}, wednesday); !got.Equal(monday) {
		t.Fatal("moving finished work moves its finish day", got)
	}
}

func TestWorkSummary(t *testing.T) {
	t.Parallel()
	monday := civil.Date(2026, 12, 28)
	open := WorkItem{Day: monday, What: "Draft the report", Pending: "Figures"}
	days := []WorkDay{{Day: monday, Worked: []WorkItem{{What: "Fixed login", Why: "People were\nlocked out", Project: "Site"}, open}}, {Day: monday.AddDate(0, 0, 1)}}
	want := "Monday, 28 December 2026\n- Site: Fixed login\n  Why: People were\n    locked out\n- Draft the report\n\nStill pending\n- Draft the report\n  Pending: Figures"
	if got := WorkSummary(days, []WorkItem{open}); got != want {
		t.Fatalf("got:\n%s", got)
	}
}
