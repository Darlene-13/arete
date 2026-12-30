package models

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/postgres"
	"github.com/Darlene-13/arete/internal/postgres/db"
)

const workPageSize = 30

type WorkItem = db.WorkItem

type WorkModel struct{ store *postgres.Store }

func NewWorkModel(store *postgres.Store) *WorkModel { return &WorkModel{store: store} }

type WorkInput struct {
	Day                         time.Time
	What, Why, Project, Pending string
	Done                        bool
}

func (in *WorkInput) check(today time.Time) error {
	in.What, in.Why, in.Pending = strings.TrimSpace(in.What), strings.TrimSpace(in.Why), strings.TrimSpace(in.Pending)
	in.Project = strings.Join(strings.Fields(in.Project), " ")
	v := fault.Invalid{}
	v.Add(in.What == "", "what", "Write what you did.")
	v.Add(utf8.RuneCountInString(in.What) > 2000, "what", "Keep what you did under 2,000 characters.")
	v.Add(utf8.RuneCountInString(in.Why) > 2000, "why", "Keep the reason under 2,000 characters.")
	v.Add(utf8.RuneCountInString(in.Pending) > 2000, "pending", "Keep what’s pending under 2,000 characters.")
	v.Add(utf8.RuneCountInString(in.Project) > 80, "project", "Keep the project name under 80 characters.")
	v.Add(in.Day.IsZero(), "day", "Choose a day.")
	v.Add(in.Day.After(today), "day", "Choose today or an earlier day.")
	return v.Err()
}

func workDoneDay(in WorkInput, before *WorkItem, today time.Time) *time.Time {
	if !in.Done {
		return nil
	}
	day := in.Day
	if before != nil {
		switch {
		case before.DoneDay == nil:
			day = today
		case !before.DoneDay.Equal(before.Day) && before.DoneDay.After(in.Day):
			day = *before.DoneDay
		}
	}
	return &day
}

func (s *WorkModel) Add(ctx context.Context, u Owner, in WorkInput) error {
	if err := in.check(u.Today()); err != nil {
		return err
	}
	return s.store.InsertWorkItem(ctx, db.InsertWorkItemParams{UserID: u.ID, Day: in.Day, What: in.What, Why: in.Why, Project: in.Project,
		Pending: in.Pending, DoneDay: workDoneDay(in, nil, u.Today())})
}

func (s *WorkModel) Get(ctx context.Context, userID, id uuid.UUID) (WorkItem, error) {
	item, err := s.store.GetWorkItem(ctx, db.GetWorkItemParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return item, fault.ErrNotFound
	}
	return item, err
}

func (s *WorkModel) Update(ctx context.Context, u Owner, id uuid.UUID, in WorkInput) error {
	if err := in.check(u.Today()); err != nil {
		return err
	}
	before, err := s.Get(ctx, u.ID, id)
	if err != nil {
		return err
	}
	return fault.Affected(s.store.UpdateWorkItem(ctx, db.UpdateWorkItemParams{ID: id, UserID: u.ID, Day: in.Day, What: in.What, Why: in.Why,
		Project: in.Project, Pending: in.Pending, DoneDay: workDoneDay(in, &before, u.Today())}))
}

func (s *WorkModel) Finish(ctx context.Context, u Owner, id uuid.UUID) error {
	return fault.Affected(s.store.FinishWorkItem(ctx, db.FinishWorkItemParams{ID: id, UserID: u.ID, Today: u.Today()}))
}

func (s *WorkModel) Reopen(ctx context.Context, userID, id uuid.UUID) error {
	return fault.Affected(s.store.ReopenWorkItem(ctx, db.ReopenWorkItemParams{ID: id, UserID: userID}))
}

func (s *WorkModel) Delete(ctx context.Context, userID, id uuid.UUID) error {
	return fault.Affected(s.store.DeleteWorkItem(ctx, db.DeleteWorkItemParams{ID: id, UserID: userID}))
}

func (s *WorkModel) Pending(ctx context.Context, userID uuid.UUID) ([]WorkItem, error) {
	return s.store.ListWorkPending(ctx, userID)
}

func (s *WorkModel) PendingCount(ctx context.Context, userID uuid.UUID) (int64, error) {
	return s.store.CountWorkPending(ctx, userID)
}

func (s *WorkModel) Projects(ctx context.Context, userID uuid.UUID) ([]string, error) {
	return s.store.ListWorkProjects(ctx, userID)
}

func (s *WorkModel) Search(ctx context.Context, userID uuid.UUID, q string, page int) ([]WorkItem, bool, error) {
	items, err := s.store.SearchWork(ctx, db.SearchWorkParams{UserID: userID, Q: q, PageSize: workPageSize + 1, PageOffset: int32(page * workPageSize)})
	if len(items) > workPageSize {
		return items[:workPageSize], true, err
	}
	return items, false, err
}

type WorkDay struct {
	Day              time.Time
	Worked, Finished []WorkItem
}

func (d WorkDay) Empty() bool { return len(d.Worked)+len(d.Finished) == 0 }

func (s *WorkModel) Days(ctx context.Context, userID uuid.UUID, from time.Time, count int) ([]WorkDay, error) {
	items, err := s.store.ListWorkBetween(ctx, db.ListWorkBetweenParams{UserID: userID, FromDay: from, ToDay: from.AddDate(0, 0, count-1)})
	out := make([]WorkDay, count)
	for i := range out {
		out[i].Day = from.AddDate(0, 0, i)
		for _, item := range items {
			switch {
			case item.Day.Equal(out[i].Day):
				out[i].Worked = append(out[i].Worked, item)
			case item.DoneDay != nil && item.DoneDay.Equal(out[i].Day):
				out[i].Finished = append(out[i].Finished, item)
			}
		}
	}
	return out, err
}

func WorkSummary(days []WorkDay, pending []WorkItem) string {
	var b strings.Builder
	line := func(indent, name, text string) {
		if text != "" {
			b.WriteString(indent + name + strings.ReplaceAll(text, "\n", "\n"+indent+"  ") + "\n")
		}
	}
	write := func(item WorkItem) {
		what := item.What
		if item.Project != "" {
			what = item.Project + ": " + what
		}
		line("", "- ", what)
		line("  ", "Why: ", item.Why)
	}
	for _, d := range days {
		if d.Empty() {
			continue
		}
		b.WriteString(d.Day.Format("Monday, 2 January 2006") + "\n")
		for _, item := range d.Worked {
			write(item)
		}
		for _, item := range d.Finished {
			line("", "- Finished: ", item.What)
		}
		b.WriteString("\n")
	}
	if len(pending) > 0 {
		b.WriteString("Still pending\n")
		for _, item := range pending {
			line("", "- ", item.What)
			line("  ", "Pending: ", item.Pending)
		}
	}
	return strings.TrimSpace(b.String())
}
