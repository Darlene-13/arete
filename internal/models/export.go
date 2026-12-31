package models

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/Darlene-13/arete/internal/civil"
	"github.com/Darlene-13/arete/internal/postgres"
)

const exportOwned = "SELECT to_jsonb(x) - 'kind' || jsonb_build_object('title', e.title, 'created_at', e.created_at, 'updated_at', e.updated_at, 'deleted_at', e.deleted_at) FROM %s x JOIN entities e USING (id) WHERE e.user_id = $1 ORDER BY e.id"

var exportTables = []struct{ Name, Query string }{
	{"journal_entries", fmt.Sprintf(exportOwned, "journal_entries")},
	{"journal_revisions", "SELECT to_jsonb(x) FROM journal_revisions x JOIN entities e ON e.id = x.entry_id WHERE e.user_id = $1 ORDER BY x.id"},
	{"notes", fmt.Sprintf(exportOwned, "notes")},
	{"goals", fmt.Sprintf(exportOwned, "goals")},
	{"milestones", "SELECT to_jsonb(x) FROM milestones x JOIN entities e ON e.id = x.goal_id WHERE e.user_id = $1 ORDER BY x.id"},
	{"tasks", "SELECT to_jsonb(x) - 'user_id' FROM tasks x WHERE user_id = $1 ORDER BY id"},
	{"task_categories", "SELECT to_jsonb(x) - 'user_id' FROM task_categories x WHERE user_id = $1 ORDER BY id"},
	{"focus_sessions", "SELECT to_jsonb(x) - 'user_id' FROM focus_sessions x WHERE user_id = $1 ORDER BY started_at, id"},
	{"work_items", "SELECT to_jsonb(x) - 'user_id' FROM work_items x WHERE user_id = $1 ORDER BY day, id"},
	{"vision_pictures", "SELECT jsonb_build_object('id', id, 'caption', caption, 'note', note, 'pin', pin, 'width', width, 'height', height, 'position', position, 'created_at', created_at) FROM vision_pictures WHERE user_id = $1 ORDER BY position, id"},
	{"vision_boards", "SELECT to_jsonb(x) - 'user_id' FROM vision_boards x WHERE user_id = $1"},
	{"vision_followups", "SELECT to_jsonb(x) FROM vision_followups x JOIN vision_pictures p ON p.id = x.picture_id WHERE p.user_id = $1 ORDER BY x.month, x.picture_id"},
	{"habits", "SELECT to_jsonb(x) - 'user_id' FROM habits x WHERE user_id = $1 ORDER BY id"},
	{"habit_entries", "SELECT to_jsonb(x) FROM habit_entries x JOIN habits h ON h.id = x.habit_id WHERE h.user_id = $1 ORDER BY x.habit_id, x.day"},
	{"exercises", "SELECT to_jsonb(x) - 'user_id' FROM exercises x WHERE user_id = $1 ORDER BY id"},
	{"routines", "SELECT to_jsonb(x) - 'user_id' FROM routines x WHERE user_id = $1 ORDER BY id"},
	{"routine_exercises", "SELECT to_jsonb(x) FROM routine_exercises x JOIN routines r ON r.id = x.routine_id WHERE r.user_id = $1 ORDER BY x.routine_id, x.position"},
	{"workouts", "SELECT to_jsonb(x) - 'user_id' FROM workouts x WHERE user_id = $1 ORDER BY id"},
	{"workout_exercises", "SELECT to_jsonb(x) FROM workout_exercises x JOIN workouts w ON w.id = x.workout_id WHERE w.user_id = $1 ORDER BY x.workout_id, x.position"},
	{"workout_sets", "SELECT to_jsonb(x) FROM workout_sets x JOIN workout_exercises we ON we.id = x.workout_exercise_id JOIN workouts w ON w.id = we.workout_id WHERE w.user_id = $1 ORDER BY x.id"},
	{"body_weights", "SELECT to_jsonb(x) - 'user_id' FROM body_weights x WHERE user_id = $1 ORDER BY day"},
	{"events", fmt.Sprintf(exportOwned, "events")},
	{"day_ratings", "SELECT to_jsonb(x) - 'user_id' FROM day_ratings x WHERE user_id = $1 ORDER BY day, dimension"},
	{"books", fmt.Sprintf(exportOwned, "books")},
	{"reading_sessions", "SELECT to_jsonb(x) FROM reading_sessions x JOIN entities e ON e.id = x.book_id WHERE e.user_id = $1 ORDER BY x.id"},
	{"learning_paths", fmt.Sprintf(exportOwned, "learning_paths")},
	{"topics", fmt.Sprintf(exportOwned, "topics")},
	{"topic_levels", "SELECT to_jsonb(x) FROM topic_levels x JOIN entities e ON e.id = x.topic_id WHERE e.user_id = $1 ORDER BY x.id"},
	{"study_sessions", "SELECT to_jsonb(x) FROM study_sessions x JOIN entities e ON e.id = x.topic_id WHERE e.user_id = $1 ORDER BY x.id"},
	{"learning_resources", "SELECT to_jsonb(x) FROM learning_resources x JOIN entities e ON e.id = x.path_id WHERE e.user_id = $1 ORDER BY x.id"},
	{"global_records", "SELECT to_jsonb(x) || jsonb_build_object('title', e.title, 'created_at', e.created_at, 'updated_at', e.updated_at, 'deleted_at', e.deleted_at) FROM global_records x JOIN entities e USING (id) WHERE e.user_id = $1 ORDER BY e.id"},
	{"global_refs", "SELECT to_jsonb(x) FROM global_refs x JOIN entities e ON e.id = x.record_id WHERE e.user_id = $1 ORDER BY x.record_id, x.field, x.target_id"},
	{"links", "SELECT to_jsonb(x) FROM links x JOIN entities e ON e.id = x.from_id WHERE e.user_id = $1 ORDER BY x.from_id, x.to_id"},
	{"tags", "SELECT to_jsonb(x) - 'user_id' FROM tags x WHERE user_id = $1 ORDER BY id"},
	{"entity_tags", "SELECT to_jsonb(x) FROM entity_tags x JOIN entities e ON e.id = x.entity_id WHERE e.user_id = $1 ORDER BY 1"},
}

type ExportModel struct{ store *postgres.Store }

func NewExportModel(store *postgres.Store) *ExportModel { return &ExportModel{store} }

func (s *ExportModel) Archive(ctx context.Context, w io.Writer, userID uuid.UUID) error {
	tx, err := s.store.Pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	zw := zip.NewWriter(w)
	for _, t := range exportTables {
		f, err := zw.Create("data/" + t.Name + ".jsonl")
		if err != nil {
			return err
		}
		rows, err := tx.Query(ctx, t.Query, userID)
		if err != nil {
			return fmt.Errorf("export %s: %w", t.Name, err)
		}
		var line json.RawMessage
		if _, err := pgx.ForEachRow(rows, []any{&line}, func() error {
			_, err := f.Write(append(line, '\n'))
			return err
		}); err != nil {
			return fmt.Errorf("export %s: %w", t.Name, err)
		}
	}
	if err := s.journal(ctx, tx, zw, userID); err != nil {
		return err
	}
	return zw.Close()
}

func (s *ExportModel) JournalMarkdown(ctx context.Context, w io.Writer, userID uuid.UUID) error {
	tx, err := s.store.Pool.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	zw := zip.NewWriter(w)
	if err := s.journal(ctx, tx, zw, userID); err != nil {
		return err
	}
	return zw.Close()
}

func (s *ExportModel) journal(ctx context.Context, tx pgx.Tx, zw *zip.Writer, userID uuid.UUID) error {
	rows, err := tx.Query(ctx, `SELECT e.id, e.title, j.entry_type, j.day, j.body_md,
		coalesce((SELECT array_agg(t.name ORDER BY t.name) FROM entity_tags et JOIN tags t ON t.id = et.tag_id WHERE et.entity_id = e.id), '{}')
		FROM journal_entries j JOIN entities e USING (id) WHERE e.user_id = $1 AND e.deleted_at IS NULL ORDER BY j.day, e.id`, userID)
	if err != nil {
		return err
	}
	var id uuid.UUID
	var title, kind, body string
	var day time.Time
	var tags []string
	_, err = pgx.ForEachRow(rows, []any{&id, &title, &kind, &day, &body, &tags}, func() error {
		f, err := zw.Create("journal/" + JournalFileName(day, title, id))
		if err != nil {
			return err
		}
		_, err = io.WriteString(f, JournalMarkdown(title, kind, day, tags, body))
		return err
	})
	return err
}

func JournalMarkdown(title, kind string, day time.Time, tags []string, body string) string {
	quote := func(v any) string { b, _ := json.Marshal(v); return string(b) }
	if tags == nil {
		tags = []string{}
	}
	return fmt.Sprintf("---\ntitle: %s\ndate: %s\ntype: %s\ntags: %s\n---\n\n%s\n", quote(title), day.Format(civil.Layout), kind, quote(tags), body)
}

func JournalFileName(day time.Time, title string, id uuid.UUID) string {
	var b strings.Builder
	for _, r := range strings.ToLower(title) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
		case b.Len() > 0 && !strings.HasSuffix(b.String(), "-"):
			b.WriteByte('-')
		}
		if b.Len() > 60 {
			break
		}
	}
	name := day.Format(civil.Layout)
	if slug := strings.Trim(b.String(), "-"); slug != "" {
		name += "-" + slug
	}
	s := id.String()
	return name + "-" + s[len(s)-6:] + ".md"
}
