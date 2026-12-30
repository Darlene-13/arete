package models

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Darlene-13/arete/internal/civil"
)

var (
	twelveHour = regexp.MustCompile(`^(1[0-2]|0?[1-9])(?::([0-5]\d))?(am|pm)$`)
	fullClock  = regexp.MustCompile(`^([01]?\d|2[0-3]):([0-5]\d)$`)
	weekdays   = map[string]time.Weekday{"monday": 1, "tuesday": 2, "wednesday": 3, "thursday": 4, "friday": 5, "saturday": 6, "sunday": 0}
)

func ParseQuickTask(text string, today time.Time) TaskInput {
	var in TaskInput
	var words []string
	for _, w := range strings.Fields(text) {
		switch {
		case len(w) > 1 && w[0] == '#' && strings.Trim(w[1:], "0123456789") != "":
			in.Category = w[1:]
		case w == "!":
			in.Starred = true
		default:
			words = append(words, w)
		}
	}
	for {
		n := in.takeLast(words, today)
		if n == 0 || n >= len(words) {
			break
		}
		words = words[:len(words)-n]
	}
	in.Title = strings.Join(words, " ")
	if in.Title == "" {
		return TaskInput{Title: strings.TrimSpace(text)}
	}
	if in.Repeats != "" && in.Due == nil {
		in.Due = &today
		if in.Repeats == "weekdays" && (today.Weekday() == time.Saturday || today.Weekday() == time.Sunday) {
			next := NextRepeat("weekdays", today, today, 0)
			in.Due = &next
		}
	}
	return in
}

func (in *TaskInput) takeLast(words []string, today time.Time) int {
	word := func(back int) string {
		if back > len(words) {
			return ""
		}
		return strings.ToLower(strings.TrimRight(words[len(words)-back], ",."))
	}
	keepsTitle := func(n int) bool { return n < len(words) }
	if in.Minute == nil {
		n, minute := 1, clockMinute(word(1))
		if minute < 0 && (word(1) == "am" || word(1) == "pm") {
			n, minute = 2, clockMinute(word(2)+word(1))
		}
		if minute >= 0 {
			if word(n+1) == "at" {
				n++
			}
			if keepsTitle(n) {
				m := int16(minute)
				in.Minute = &m
				return n
			}
		}
	}
	if in.Repeats == "" && word(2) == "every" && keepsTitle(2) {
		if every, ok := map[string]string{"day": "daily", "weekday": "weekdays", "week": "weekly", "month": "monthly"}[word(1)]; ok {
			in.Repeats = every
			return 2
		}
		if day, ok := weekdays[word(1)]; ok && in.Due == nil {
			in.Repeats, in.Due = "weekly", on(today, day)
			return 2
		}
	}
	if in.Due != nil {
		return 0
	}
	day, n := dayPhrase(word, today)
	if n == 0 {
		return 0
	}
	if word(n+1) == "on" || word(n+1) == "by" {
		n++
	}
	if !keepsTitle(n) {
		return 0
	}
	in.Due = day
	return n
}

func clockMinute(s string) int {
	if m := twelveHour.FindStringSubmatch(s); m != nil {
		hour, _ := strconv.Atoi(m[1])
		minute, _ := strconv.Atoi(m[2])
		hour %= 12
		if m[3] == "pm" {
			hour += 12
		}
		return hour*60 + minute
	}
	if m := fullClock.FindStringSubmatch(s); m != nil {
		hour, _ := strconv.Atoi(m[1])
		minute, _ := strconv.Atoi(m[2])
		return hour*60 + minute
	}
	return -1
}

func on(today time.Time, day time.Weekday) *time.Time {
	ahead := (int(day) - int(today.Weekday()) + 7) % 7
	if ahead == 0 {
		ahead = 7
	}
	d := today.AddDate(0, 0, ahead)
	return &d
}

func dayPhrase(word func(int) string, today time.Time) (*time.Time, int) {
	after := func(days int) *time.Time { d := today.AddDate(0, 0, days); return &d }
	switch word(1) {
	case "today", "tonight":
		return after(0), 1
	case "tomorrow":
		return after(1), 1
	case "week":
		if word(2) == "next" {
			return on(today, time.Monday), 2
		}
	case "day", "days", "weeks":
		if n, err := strconv.Atoi(word(2)); err == nil && word(3) == "in" && n > 0 && n < 1000 {
			if word(1) == "weeks" {
				n *= 7
			}
			return after(n), 3
		}
	}
	if day, ok := weekdays[word(1)]; ok && word(2) != "next" && word(2) != "last" && word(2) != "every" {
		return on(today, day), 1
	}
	for _, layout := range []string{"2 January", "2 Jan"} {
		for _, text := range []string{word(2) + " " + word(1), word(1) + " " + word(2)} {
			if d, err := time.Parse(layout+" 2006", text+" 2000"); err == nil {
				for year := today.Year(); year <= today.Year()+8; year++ {
					if next := civil.Date(year, d.Month(), d.Day()); !next.Before(today) && next.Day() == d.Day() {
						return &next, 2
					}
				}
			}
		}
	}
	return nil, 0
}
