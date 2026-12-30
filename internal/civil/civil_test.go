package civil

import (
	"testing"
	"time"
)

func TestDayBelongsToOwnersClock(t *testing.T) {
	nairobi, _ := time.LoadLocation("Africa/Nairobi")
	late := time.Date(2026, 12, 30, 22, 30, 0, 0, time.UTC)
	if got := Of(late, nairobi, 0); !got.Equal(Date(2026, 12, 31)) {
		t.Errorf("midnight start: %v", got)
	}
	if got := Of(late, nairobi, 3); !got.Equal(Date(2026, 12, 30)) {
		t.Errorf("3 am start keeps late writing on the evening before: %v", got)
	}
}

func TestBoundsAgreeWithOfAcrossDaylightSaving(t *testing.T) {
	for _, zone := range []string{"America/New_York", "Europe/London", "Australia/Lord_Howe", "Africa/Cairo", "Africa/Nairobi"} {
		t.Run(zone, func(t *testing.T) { agree(t, zone) })
	}
}

func agree(t *testing.T, zone string) {
	loc, err := time.LoadLocation(zone)
	if err != nil {
		t.Fatal(err)
	}
	for startsAt := range 7 {
		for h := range 24 * 365 {
			at := time.Date(2026, 1, 1, h, 30, 0, 0, time.UTC)
			day := Of(at, loc, startsAt)
			if start, end := Bounds(day, loc, startsAt); at.Before(start) || !at.Before(end) {
				t.Fatalf("starts at %d: %v was placed on %v, whose bounds are %v to %v", startsAt, at, day, start, end)
			}
		}
	}
}
