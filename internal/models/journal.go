package models

import (
	"context"
	"errors"
	"slices"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/postgres"
	"github.com/Darlene-13/arete/internal/postgres/db"
)

var JournalTypes = []string{"free", "daily", "gratitude", "reflection", "lesson", "experience", "observation", JournalStoic}

const JournalPageSize = 30

type JournalEntry = db.GetJournalEntryRow

type JournalInput struct {
	ID        uuid.UUID
	Title     string
	Type      string
	Day       time.Time
	Body      string
	Tags      []string
	Version   int32
	Overwrite bool
	Draft     bool
}

type JournalModel struct{ store *postgres.Store }

func NewJournalModel(store *postgres.Store) *JournalModel { return &JournalModel{store} }

func (s *JournalModel) Save(ctx context.Context, userID uuid.UUID, in JournalInput) (int32, error) {
	d := EntityDraft{ID: in.ID, Kind: KindJournal, Title: in.Title, Body: in.Body, Tags: in.Tags}
	v := fault.Invalid{}
	d.Check(v, false)
	v.Add(!slices.Contains(JournalTypes, in.Type), "type", "Choose a kind of entry.")
	v.Add(in.Day.IsZero(), "day", "Choose a date.")
	if err := v.Err(); err != nil {
		return 0, err
	}
	var version int32
	err := s.store.InTx(ctx, func(q *db.Queries) error {
		current, err := q.GetJournalEntry(ctx, db.GetJournalEntryParams{ID: in.ID, UserID: userID})
		if errors.Is(err, pgx.ErrNoRows) {
			if in.Version != 0 {
				return fault.ErrNotFound
			}
			if _, err := q.GetEntity(ctx, db.GetEntityParams{ID: in.ID, UserID: userID}); !errors.Is(err, pgx.ErrNoRows) {
				if err == nil {
					return fault.ErrNotFound
				}
				return err
			}
			version = 1
			if err := CreateEntity(ctx, q, userID, d); err != nil {
				return err
			}
			return q.InsertJournalEntry(ctx, db.InsertJournalEntryParams{ID: in.ID, EntryType: in.Type, Day: in.Day, BodyMd: in.Body, Draft: in.Draft})
		}
		if err != nil {
			return err
		}
		expected := in.Version
		if expected != current.Version {
			same := current.Title == in.Title && current.BodyMd == in.Body && current.EntryType == in.Type && current.Day.Equal(in.Day) && current.Draft == in.Draft
			switch {
			case same:
				version = current.Version
				return nil
			case !in.Overwrite:
				version = current.Version
				return fault.ErrConflict
			}
			expected = current.Version
			if err := keepRevision(ctx, q, current, "conflict"); err != nil {
				return err
			}
		} else if current.BodyMd != in.Body || current.Title != in.Title {
			due, err := q.LatestRevisionTime(ctx, in.ID)
			if err != nil {
				return err
			}
			if due && (current.BodyMd != "" || current.Title != "") {
				if err := keepRevision(ctx, q, current, "checkpoint"); err != nil {
					return err
				}
			}
		}
		if version, err = UpdateEntity(ctx, q, userID, d, expected); err != nil {
			return err
		}
		return q.UpdateJournalEntry(ctx, db.UpdateJournalEntryParams{ID: in.ID, EntryType: in.Type, Day: in.Day, BodyMd: in.Body, Draft: in.Draft})
	})
	return version, err
}

func keepRevision(ctx context.Context, q *db.Queries, e JournalEntry, reason string) error {
	return q.InsertRevision(ctx, db.InsertRevisionParams{EntryID: e.ID, Version: e.Version, Title: e.Title, BodyMd: e.BodyMd, Reason: reason})
}

func (s *JournalModel) Get(ctx context.Context, userID, id uuid.UUID) (JournalEntry, error) {
	e, err := s.store.GetJournalEntry(ctx, db.GetJournalEntryParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return e, fault.ErrNotFound
	}
	return e, err
}

type JournalFilter struct {
	Type, Query, Tag *string
	From, To         *time.Time
	Page             int
	HideDrafts       bool
}

func (s *JournalModel) List(ctx context.Context, userID uuid.UUID, f JournalFilter) ([]db.ListJournalEntriesRow, bool, error) {
	rows, err := s.store.ListJournalEntries(ctx, db.ListJournalEntriesParams{
		UserID: userID, HideStoic: f.Type == nil && f.Query == nil && f.Tag == nil, HideDrafts: f.HideDrafts, EntryType: f.Type, Q: f.Query, Tag: f.Tag, FromDay: f.From, ToDay: f.To,
		RowLimit: JournalPageSize + 1, RowOffset: int32(f.Page * JournalPageSize)})
	if len(rows) > JournalPageSize {
		return rows[:JournalPageSize], true, err
	}
	return rows, false, err
}

func (s *JournalModel) Drafts(ctx context.Context, userID uuid.UUID) ([]db.ListJournalEntriesRow, error) {
	rows, err := s.store.ListJournalDrafts(ctx, userID)
	out := make([]db.ListJournalEntriesRow, len(rows))
	for i, r := range rows {
		out[i] = db.ListJournalEntriesRow(r)
	}
	return out, err
}

func (s *JournalModel) Months(ctx context.Context, userID uuid.UUID) ([]db.JournalMonthsRow, error) {
	return s.store.JournalMonths(ctx, userID)
}

func (s *JournalModel) Revisions(ctx context.Context, userID, id uuid.UUID) ([]db.ListRevisionsRow, error) {
	return s.store.ListRevisions(ctx, db.ListRevisionsParams{EntryID: id, UserID: userID})
}

func (s *JournalModel) Revision(ctx context.Context, userID, id, revision uuid.UUID) (db.JournalRevision, error) {
	r, err := s.store.GetRevision(ctx, db.GetRevisionParams{ID: revision, EntryID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return r, fault.ErrNotFound
	}
	return r, err
}

func (s *JournalModel) RestoreRevision(ctx context.Context, userID, id, revision uuid.UUID) error {
	return s.store.InTx(ctx, func(q *db.Queries) error {
		current, err := q.GetJournalEntry(ctx, db.GetJournalEntryParams{ID: id, UserID: userID})
		if errors.Is(err, pgx.ErrNoRows) {
			return fault.ErrNotFound
		} else if err != nil {
			return err
		}
		r, err := q.GetRevision(ctx, db.GetRevisionParams{ID: revision, EntryID: id, UserID: userID})
		if errors.Is(err, pgx.ErrNoRows) {
			return fault.ErrNotFound
		} else if err != nil {
			return err
		}
		tags, err := q.ListEntityTags(ctx, id)
		if err != nil {
			return err
		}
		if err := keepRevision(ctx, q, current, "restore"); err != nil {
			return err
		}
		if _, err := UpdateEntity(ctx, q, userID, EntityDraft{ID: id, Kind: KindJournal, Title: r.Title, Body: r.BodyMd, Tags: tags}, current.Version); err != nil {
			return err
		}
		return q.UpdateJournalEntry(ctx, db.UpdateJournalEntryParams{ID: id, EntryType: current.EntryType, Day: current.Day, BodyMd: r.BodyMd, Draft: current.Draft})
	})
}
