package models

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/postgres"
	"github.com/Darlene-13/arete/internal/postgres/db"
)

var (
	BookStatuses   = []string{"want_to_read", "reading", "completed", "paused", "abandoned"}
	BookCategories = []string{"Computer Science", "Software Engineering", "Artificial Intelligence", "Distributed Systems", "Databases",
		"Philosophy", "Literature", "Psychology", "Business", "Leadership", "History", "Personal Development", "Other"}
)

type Book = db.GetBookRow

type BookInput struct {
	ID                 uuid.UUID
	Title, Author      string
	Category, Status   string
	Why, Aims          string
	Pages              *int32
	Started, Completed *time.Time
	Rating             *int16
	Tags               []string
	Version            int32
}

type LibraryModel struct{ store *postgres.Store }

func NewLibraryModel(store *postgres.Store) *LibraryModel { return &LibraryModel{store} }

func (in *BookInput) prepare(today time.Time) (EntityDraft, error) {
	in.Title, in.Author, in.Category = strings.TrimSpace(in.Title), strings.TrimSpace(in.Author), strings.TrimSpace(in.Category)
	in.Why, in.Aims = strings.TrimSpace(in.Why), strings.TrimSpace(in.Aims)
	if in.Category == "" {
		in.Category = "Other"
	}
	d := EntityDraft{ID: in.ID, Kind: KindBook, Title: in.Title, Body: strings.TrimSpace(strings.Join([]string{in.Author, in.Category, in.Why, in.Aims}, "\n")), Tags: in.Tags}
	v := fault.Invalid{}
	d.Check(v, true)
	v.Add(len(in.Author) > 300, "author", "Keep the author under 300 characters.")
	v.Add(len(in.Category) > 80, "category", "Keep the category under 80 characters.")
	v.Add(utf8.RuneCountInString(in.Why) > 2000, "why", "Keep your reason under 2,000 characters.")
	v.Add(utf8.RuneCountInString(in.Aims) > 2000, "aims", "Keep this under 2,000 characters.")
	v.Add(!slices.Contains(BookStatuses, in.Status), "status", "Choose a reading status.")
	v.Add(in.Pages != nil && (*in.Pages < 1 || *in.Pages > 100_000), "pages", "Enter the number of pages.")
	v.Add(in.Rating != nil && (*in.Rating < 1 || *in.Rating > 5), "rating", "Ratings run from 1 to 5.")
	v.Add(in.Started != nil && in.Completed != nil && in.Completed.Before(*in.Started), "completed", "The completion date is before the start date.")
	if in.Status == "completed" && in.Completed == nil {
		in.Completed = &today
	}
	return d, v.Err()
}

func (s *LibraryModel) Create(ctx context.Context, u Owner, in BookInput) (uuid.UUID, error) {
	in.ID = uuid.NewV7()
	d, err := in.prepare(u.Today())
	if err != nil {
		return in.ID, err
	}
	return in.ID, s.store.InTx(ctx, func(q *db.Queries) error {
		if err := CreateEntity(ctx, q, u.ID, d); err != nil {
			return err
		}
		return q.InsertBook(ctx, db.InsertBookParams{ID: in.ID, Author: in.Author, Category: in.Category, Status: in.Status,
			PageCount: in.Pages, StartedDay: in.Started, CompletedDay: in.Completed, Rating: in.Rating, Why: in.Why, Aims: in.Aims})
	})
}

func (s *LibraryModel) Update(ctx context.Context, u Owner, in BookInput) error {
	d, err := in.prepare(u.Today())
	if err != nil {
		return err
	}
	return s.store.InTx(ctx, func(q *db.Queries) error {
		if _, err := UpdateEntity(ctx, q, u.ID, d, in.Version); err != nil {
			return err
		}
		return q.UpdateBook(ctx, db.UpdateBookParams{ID: in.ID, Author: in.Author, Category: in.Category, Status: in.Status,
			PageCount: in.Pages, StartedDay: in.Started, CompletedDay: in.Completed, Rating: in.Rating, Why: in.Why, Aims: in.Aims})
	})
}

func (s *LibraryModel) Get(ctx context.Context, userID, id uuid.UUID) (Book, error) {
	b, err := s.store.GetBook(ctx, db.GetBookParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return b, fault.ErrNotFound
	}
	return b, err
}

func (s *LibraryModel) List(ctx context.Context, userID uuid.UUID, status, category *string) ([]db.ListBooksRow, error) {
	return s.store.ListBooks(ctx, db.ListBooksParams{UserID: userID, Status: status, Category: category})
}

func (s *LibraryModel) CategoriesInUse(ctx context.Context, userID uuid.UUID) ([]string, error) {
	return s.store.ListBookCategories(ctx, userID)
}

func (s *LibraryModel) Sessions(ctx context.Context, userID, id uuid.UUID) ([]db.ReadingSession, error) {
	return s.store.ListReadingSessions(ctx, db.ListReadingSessionsParams{BookID: id, UserID: userID})
}

func (s *LibraryModel) LogSession(ctx context.Context, u Owner, bookID uuid.UUID, day time.Time, page, minutes *int32) error {
	b, err := s.Get(ctx, u.ID, bookID)
	if err != nil {
		return err
	}
	v := fault.Invalid{}
	v.Add(day.IsZero(), "day", "Choose a date.")
	v.Add(day.After(u.Today()), "day", "That day has not happened yet.")
	v.Add(page == nil && minutes == nil, "page", "Record the page you reached, the minutes you read, or both.")
	v.Add(page != nil && (*page < 0 || (b.PageCount != nil && *page > *b.PageCount)), "page", "That page is outside this book.")
	v.Add(minutes != nil && (*minutes < 1 || *minutes > 1440), "minutes", "Enter between 1 and 1440 minutes.")
	if err := v.Err(); err != nil {
		return err
	}
	return s.store.InTx(ctx, func(q *db.Queries) error {
		if err := fault.Affected(q.InsertReadingSession(ctx, db.InsertReadingSessionParams{BookID: bookID, UserID: u.ID, Day: day, EndPage: page, Minutes: minutes})); err != nil {
			return err
		}
		return q.StartBookIfWaiting(ctx, db.StartBookIfWaitingParams{ID: bookID, StartedDay: &day})
	})
}

func (s *LibraryModel) DeleteSession(ctx context.Context, userID, id uuid.UUID) (bookID uuid.UUID, err error) {
	bookID, err = s.store.DeleteReadingSession(ctx, db.DeleteReadingSessionParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return bookID, fault.ErrNotFound
	}
	return bookID, err
}
