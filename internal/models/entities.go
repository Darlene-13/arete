package models

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/postgres"
	"github.com/Darlene-13/arete/internal/postgres/db"
)

const (
	KindJournal = "journal_entry"
	KindNote    = "note"
	KindGoal    = "goal"
	KindEvent   = "event"
	KindBook    = "book"
	KindPath    = "learning_path"
	KindTopic   = "topic"

	KindProfile    = "global_profile"
	KindCountry    = "country"
	KindPathway    = "pathway"
	KindUniversity = "university"
	KindProgramme  = "programme"
	KindFunding    = "funding"

	MaxTitle = 300
	MaxBody  = 200_000
)

type EntityDraft struct {
	ID    uuid.UUID
	Kind  string
	Title string
	Body  string
	Tags  []string
}

func CreateEntity(ctx context.Context, q *db.Queries, userID uuid.UUID, d EntityDraft) error {
	if err := q.InsertEntity(ctx, db.InsertEntityParams{ID: d.ID, UserID: userID, Kind: d.Kind, Title: d.Title, Body: d.Body}); err != nil {
		return err
	}
	return setTags(ctx, q, userID, d.ID, d.Tags)
}

func UpdateEntity(ctx context.Context, q *db.Queries, userID uuid.UUID, d EntityDraft, version int32) (int32, error) {
	next, err := q.UpdateEntity(ctx, db.UpdateEntityParams{ID: d.ID, UserID: userID, Kind: d.Kind, Title: d.Title, Body: d.Body, Version: version})
	if errors.Is(err, pgx.ErrNoRows) {
		e, err := q.GetEntity(ctx, db.GetEntityParams{ID: d.ID, UserID: userID})
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && (e.DeletedAt != nil || e.Kind != d.Kind)) {
			return 0, fault.ErrNotFound
		}
		if err != nil {
			return 0, err
		}
		return e.Version, fault.ErrConflict
	}
	if err != nil {
		return 0, err
	}
	return next, setTags(ctx, q, userID, d.ID, d.Tags)
}

func setTags(ctx context.Context, q *db.Queries, userID, id uuid.UUID, tags []string) error {
	if err := q.ClearEntityTags(ctx, id); err != nil {
		return err
	}
	for _, name := range tags {
		tagID, err := q.UpsertTag(ctx, db.UpsertTagParams{UserID: userID, Name: name})
		if err != nil {
			return err
		}
		if err := q.AddEntityTag(ctx, db.AddEntityTagParams{EntityID: id, TagID: tagID}); err != nil {
			return err
		}
	}
	return nil
}

func ParseTags(s string) []string {
	var out []string
	seen := map[string]bool{}
	for part := range strings.SplitSeq(s, ",") {
		t := strings.Join(strings.Fields(strings.TrimLeft(strings.TrimSpace(part), "#")), " ")
		if key := strings.ToLower(t); t != "" && !seen[key] {
			seen[key] = true
			out = append(out, t)
		}
	}
	return out
}

func (d EntityDraft) Check(v fault.Invalid, titleRequired bool) {
	v.Add(titleRequired && strings.TrimSpace(d.Title) == "", "title", "Give this a title.")
	v.Add(utf8.RuneCountInString(d.Title) > MaxTitle, "title", "Keep the title under 300 characters.")
	v.Add(utf8.RuneCountInString(d.Body) > MaxBody, "body", "This is longer than 200,000 characters. Split it into two entries.")
	v.Add(!utf8.ValidString(d.Title) || !utf8.ValidString(d.Body) || strings.ContainsRune(d.Title+d.Body, 0), "body", "This contains characters that cannot be stored.")
	v.Add(len(d.Tags) > 20, "tags", "Use up to 20 tags.")
	for _, t := range d.Tags {
		v.Add(utf8.RuneCountInString(t) > 50, "tags", "Keep each tag under 50 characters.")
	}
}

type EntityModel struct{ store *postgres.Store }

func NewEntityModel(store *postgres.Store) *EntityModel { return &EntityModel{store} }

func (s *EntityModel) Get(ctx context.Context, userID, id uuid.UUID) (db.GetEntityRow, error) {
	e, err := s.store.GetEntity(ctx, db.GetEntityParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return e, fault.ErrNotFound
	}
	return e, err
}

func (s *EntityModel) Trash(ctx context.Context, userID, id uuid.UUID) error {
	return s.store.InTx(ctx, func(q *db.Queries) error {
		if err := fault.Affected(q.TrashEntity(ctx, db.TrashEntityParams{ID: id, UserID: userID})); err != nil {
			return err
		}
		return q.TrashTopicsOfPath(ctx, db.TrashTopicsOfPathParams{PathID: id, UserID: userID})
	})
}

func (s *EntityModel) Restore(ctx context.Context, userID, id uuid.UUID) error {
	return s.store.InTx(ctx, func(q *db.Queries) error {
		if err := q.RestoreTopicsOfPath(ctx, db.RestoreTopicsOfPathParams{PathID: id, UserID: userID}); err != nil {
			return err
		}
		return fault.Affected(q.RestoreEntity(ctx, db.RestoreEntityParams{ID: id, UserID: userID}))
	})
}

func (s *EntityModel) Destroy(ctx context.Context, userID, id uuid.UUID) error {
	return s.store.InTx(ctx, func(q *db.Queries) error {
		if err := q.DestroyTopicsOfPath(ctx, db.DestroyTopicsOfPathParams{PathID: id, UserID: userID}); err != nil {
			return err
		}
		return fault.Affected(q.DestroyEntity(ctx, db.DestroyEntityParams{ID: id, UserID: userID}))
	})
}

func (s *EntityModel) ListTrash(ctx context.Context, userID uuid.UUID) ([]db.ListTrashRow, error) {
	return s.store.ListTrash(ctx, userID)
}

func (s *EntityModel) Search(ctx context.Context, userID uuid.UUID, q string) ([]db.SearchEntitiesRow, error) {
	if q = strings.TrimSpace(q); q == "" {
		return nil, nil
	}
	return s.store.SearchEntities(ctx, db.SearchEntitiesParams{UserID: userID, Q: q})
}

func (s *EntityModel) ByTag(ctx context.Context, userID uuid.UUID, tag string) ([]db.ListEntitiesByTagRow, error) {
	return s.store.ListEntitiesByTag(ctx, db.ListEntitiesByTagParams{UserID: userID, Tag: tag})
}

func (s *EntityModel) TagsInUse(ctx context.Context, userID uuid.UUID) ([]db.ListTagsInUseRow, error) {
	return s.store.ListTagsInUse(ctx, userID)
}

func (s *EntityModel) Tags(ctx context.Context, id uuid.UUID) ([]string, error) {
	return s.store.ListEntityTags(ctx, id)
}

func (s *EntityModel) Linked(ctx context.Context, userID, id uuid.UUID) ([]db.ListLinkedRow, error) {
	return s.store.ListLinked(ctx, db.ListLinkedParams{ID: id, UserID: userID})
}

func (s *EntityModel) Candidates(ctx context.Context, userID, id uuid.UUID, q string) ([]db.LinkCandidatesRow, error) {
	if q = strings.TrimSpace(q); q == "" {
		return nil, nil
	}
	return s.store.LinkCandidates(ctx, db.LinkCandidatesParams{UserID: userID, ID: id, Q: q})
}

func (s *EntityModel) Link(ctx context.Context, userID, a, b uuid.UUID) error {
	_, err := s.store.InsertLink(ctx, db.InsertLinkParams{UserID: userID, FromID: a, ToID: b})
	return err
}

func (s *EntityModel) Unlink(ctx context.Context, userID, a, b uuid.UUID) error {
	return s.store.DeleteLink(ctx, db.DeleteLinkParams{UserID: userID, A: a, B: b})
}
