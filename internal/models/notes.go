package models

import (
	"context"
	"errors"
	"net/url"
	"slices"
	"strings"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/postgres"
	"github.com/Darlene-13/arete/internal/postgres/db"
)

var NoteTypes = []string{"capture", "idea", "question", "observation", "principle", "quote", "argument", "essay_idea", "research_question", "passage", "lesson"}

const NotePageSize = 40

type Note = db.GetNoteRow

type NoteInput struct {
	ID      uuid.UUID
	Title   string
	Type    string
	Body    string
	Source  string
	Locator string
	Tags    []string
	Version int32
	About   *uuid.UUID
}

type NoteModel struct{ store *postgres.Store }

func NewNoteModel(store *postgres.Store) *NoteModel { return &NoteModel{store} }

func (in *NoteInput) prepare() (EntityDraft, error) {
	in.Title, in.Source, in.Locator = strings.TrimSpace(in.Title), strings.TrimSpace(in.Source), strings.TrimSpace(in.Locator)
	if in.Title == "" {
		in.Title = firstLine(in.Body)
	}
	d := EntityDraft{ID: in.ID, Kind: KindNote, Title: in.Title, Body: in.Body, Tags: in.Tags}
	v := fault.Invalid{}
	v.Add(strings.TrimSpace(in.Body) == "" && in.Title == "", "body", "Write something first.")
	d.Check(v, false)
	v.Add(!slices.Contains(NoteTypes, in.Type), "type", "Choose a kind of note.")
	v.Add(!ValidLink(in.Source), "source", "Links must start with http:// or https://.")
	v.Add(len(in.Locator) > 100, "locator", "Keep the location under 100 characters.")
	return d, v.Err()
}

func ValidLink(s string) bool {
	if s == "" {
		return true
	}
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" && len(s) <= 2000
}

func firstLine(body string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(body), "\n")
	line = strings.TrimSpace(strings.TrimLeft(line, "#>*- "))
	if r := []rune(line); len(r) > 80 {
		cut := string(r[:80])
		if i := strings.LastIndex(cut, " "); i > 40 {
			cut = cut[:i]
		}
		return cut + "…"
	}
	return line
}

func Optional(s string) *string {
	if s = strings.TrimSpace(s); s == "" {
		return nil
	}
	return &s
}

func (s *NoteModel) Create(ctx context.Context, userID uuid.UUID, in NoteInput) (uuid.UUID, error) {
	in.ID = uuid.NewV7()
	d, err := in.prepare()
	if err != nil {
		return in.ID, err
	}
	return in.ID, s.store.InTx(ctx, func(q *db.Queries) error {
		if err := CreateEntity(ctx, q, userID, d); err != nil {
			return err
		}
		if err := q.InsertNote(ctx, db.InsertNoteParams{ID: in.ID, NoteType: in.Type, BodyMd: in.Body, SourceUrl: Optional(in.Source), Locator: Optional(in.Locator)}); err != nil {
			return err
		}
		if in.About != nil {
			return fault.Affected(q.InsertLink(ctx, db.InsertLinkParams{UserID: userID, FromID: in.ID, ToID: *in.About}))
		}
		return nil
	})
}

func (s *NoteModel) Update(ctx context.Context, userID uuid.UUID, in NoteInput) error {
	d, err := in.prepare()
	if err != nil {
		return err
	}
	return s.store.InTx(ctx, func(q *db.Queries) error {
		if _, err := UpdateEntity(ctx, q, userID, d, in.Version); err != nil {
			return err
		}
		return q.UpdateNote(ctx, db.UpdateNoteParams{ID: in.ID, NoteType: in.Type, BodyMd: in.Body, SourceUrl: Optional(in.Source), Locator: Optional(in.Locator)})
	})
}

func (s *NoteModel) Get(ctx context.Context, userID, id uuid.UUID) (Note, error) {
	n, err := s.store.GetNote(ctx, db.GetNoteParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return n, fault.ErrNotFound
	}
	return n, err
}

func (s *NoteModel) List(ctx context.Context, userID uuid.UUID, noteType *string, page int) ([]db.ListNotesRow, bool, error) {
	rows, err := s.store.ListNotes(ctx, db.ListNotesParams{UserID: userID, NoteType: noteType, RowLimit: NotePageSize + 1, RowOffset: int32(page * NotePageSize)})
	if len(rows) > NotePageSize {
		return rows[:NotePageSize], true, err
	}
	return rows, false, err
}

func (s *NoteModel) About(ctx context.Context, userID, id uuid.UUID) ([]db.ListNotesLinkedToRow, error) {
	return s.store.ListNotesLinkedTo(ctx, db.ListNotesLinkedToParams{ID: id, UserID: userID})
}
