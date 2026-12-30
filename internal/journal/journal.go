package journal

import (
	"context"
	"errors"
	"slices"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/Darlene-13/arete/internal/database"
	"github.com/Darlene-13/arete/internal/database/db"
	"github.com/Darlene-13/arete/internal/entity"
	"github.com/Darlene-13/arete/internal/fault"
)

var Types = []string{"free", "daily", "gratitude", "reflection", "lesson", "experience", "observation"}

const PageSize = 30

type Entry = db.GetJournalEntryRow

type Input struct {
	ID        uuid.UUID
	Title     string
	Type      string
	Day       time.Time
	Body      string
	Tags      []string
	Version   int32
	Overwrite bool
}

type Service struct{ store *database.Store }

func New(store *database.Store) *Service { return &Service{store} }

func (s *Service) Save(ctx context.Context, userID uuid.UUID, in Input) (int32, error) {
	d := entity.Draft{ID: in.ID, Kind: entity.Journal, Title: in.Title, Body: in.Body, Tags: in.Tags}
	v := fault.Invalid{}
	d.Check(v, false)
	v.Add(!slices.Contains(Types, in.Type), "type", "Choose a kind of entry.")
	v.Add(in.Day.IsZero(), "day", "Choose a date.")
	if err := v.Err(); err != nil {
		return 0, err
	}
	var version int32
	err := s.store.InTx(ctx, func(q *db.Queries) error {
		current, err := q.GetJournalEntry(ctx, db.GetJournalEntryParams{ID: in.ID, UserID: userID})
		if errors.Is(err, pgx.ErrNoRows) {
			if in.Version != 0 {
				return fault.NotFound
			}
			if _, err := q.GetEntity(ctx, db.GetEntityParams{ID: in.ID, UserID: userID}); !errors.Is(err, pgx.ErrNoRows) {
				if err == nil {
					return fault.NotFound
				}
				return err
			}
			version = 1
			if err := entity.Create(ctx, q, userID, d); err != nil {
				return err
			}
			return q.InsertJournalEntry(ctx, db.InsertJournalEntryParams{ID: in.ID, EntryType: in.Type, Day: in.Day, BodyMd: in.Body})
		}
		if err != nil {
			return err
		}
		expected := in.Version
		if expected != current.Version {
			same := current.Title == in.Title && current.BodyMd == in.Body && current.EntryType == in.Type && current.Day.Equal(in.Day)
			switch {
			case same:
				version = current.Version
				return nil
			case !in.Overwrite:
				version = current.Version
				return fault.Conflict
			}
			expected = current.Version
			if err := keep(ctx, q, current, "conflict"); err != nil {
				return err
			}
		} else if current.BodyMd != in.Body || current.Title != in.Title {
			due, err := q.LatestRevisionTime(ctx, in.ID)
			if err != nil {
				return err
			}
			if due && (current.BodyMd != "" || current.Title != "") {
				if err := keep(ctx, q, current, "checkpoint"); err != nil {
					return err
				}
			}
		}
		if version, err = entity.Update(ctx, q, userID, d, expected); err != nil {
			return err
		}
		return q.UpdateJournalEntry(ctx, db.UpdateJournalEntryParams{ID: in.ID, EntryType: in.Type, Day: in.Day, BodyMd: in.Body})
	})
	return version, err
}

func keep(ctx context.Context, q *db.Queries, e Entry, reason string) error {
	return q.InsertRevision(ctx, db.InsertRevisionParams{EntryID: e.ID, Version: e.Version, Title: e.Title, BodyMd: e.BodyMd, Reason: reason})
}

func (s *Service) Get(ctx context.Context, userID, id uuid.UUID) (Entry, error) {
	e, err := s.store.GetJournalEntry(ctx, db.GetJournalEntryParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return e, fault.NotFound
	}
	return e, err
}

type Filter struct {
	Type, Query, Tag *string
	From, To         *time.Time
	Page             int
}

func (s *Service) List(ctx context.Context, userID uuid.UUID, f Filter) ([]db.ListJournalEntriesRow, bool, error) {
	rows, err := s.store.ListJournalEntries(ctx, db.ListJournalEntriesParams{
		UserID: userID, EntryType: f.Type, Q: f.Query, Tag: f.Tag, FromDay: f.From, ToDay: f.To,
		RowLimit: PageSize + 1, RowOffset: int32(f.Page * PageSize)})
	if len(rows) > PageSize {
		return rows[:PageSize], true, err
	}
	return rows, false, err
}

func (s *Service) Months(ctx context.Context, userID uuid.UUID) ([]db.JournalMonthsRow, error) {
	return s.store.JournalMonths(ctx, userID)
}

func (s *Service) Revisions(ctx context.Context, userID, id uuid.UUID) ([]db.ListRevisionsRow, error) {
	return s.store.ListRevisions(ctx, db.ListRevisionsParams{EntryID: id, UserID: userID})
}

func (s *Service) Revision(ctx context.Context, userID, id, revision uuid.UUID) (db.JournalRevision, error) {
	r, err := s.store.GetRevision(ctx, db.GetRevisionParams{ID: revision, EntryID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return r, fault.NotFound
	}
	return r, err
}

func (s *Service) RestoreRevision(ctx context.Context, userID, id, revision uuid.UUID) error {
	return s.store.InTx(ctx, func(q *db.Queries) error {
		current, err := q.GetJournalEntry(ctx, db.GetJournalEntryParams{ID: id, UserID: userID})
		if errors.Is(err, pgx.ErrNoRows) {
			return fault.NotFound
		} else if err != nil {
			return err
		}
		r, err := q.GetRevision(ctx, db.GetRevisionParams{ID: revision, EntryID: id, UserID: userID})
		if errors.Is(err, pgx.ErrNoRows) {
			return fault.NotFound
		} else if err != nil {
			return err
		}
		tags, err := q.ListEntityTags(ctx, id)
		if err != nil {
			return err
		}
		if err := keep(ctx, q, current, "restore"); err != nil {
			return err
		}
		if _, err := entity.Update(ctx, q, userID, entity.Draft{ID: id, Kind: entity.Journal, Title: r.Title, Body: r.BodyMd, Tags: tags}, current.Version); err != nil {
			return err
		}
		return q.UpdateJournalEntry(ctx, db.UpdateJournalEntryParams{ID: id, EntryType: current.EntryType, Day: current.Day, BodyMd: r.BodyMd})
	})
}
