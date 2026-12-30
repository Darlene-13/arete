package export

import (
	"context"
	"slices"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/Darlene-13/arete/internal/civil"
	"github.com/Darlene-13/arete/internal/testdb"
)

func TestExportCoversEveryTable(t *testing.T) {
	t.Parallel()
	store, ctx := testdb.Open(t), context.Background()
	excluded := []string{"schema_migrations", "users", "sessions", "login_throttle", "auth_events", "entities"}
	rows, err := store.Pool.Query(ctx, "SELECT table_name::text FROM information_schema.tables WHERE table_schema = 'public' AND table_type = 'BASE TABLE'")
	if err != nil {
		t.Fatal(err)
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range names {
		covered := slices.ContainsFunc(tables, func(x struct{ Name, Query string }) bool { return x.Name == n })
		if !covered && !slices.Contains(excluded, n) {
			t.Errorf("table %s is missing from the export", n)
		}
	}
}

func TestFileNames(t *testing.T) {
	t.Parallel()
	id := uuid.MustParse("01941a2b-0000-7000-8000-000000abcdef")
	day := civil.Date(2026, 12, 30)
	for title, want := range map[string]string{
		"":                       "2026-12-30-abcdef.md",
		"../../etc/passwd":       "2026-12-30-etc-passwd-abcdef.md",
		"Café, at 9:00 / Notes!": "2026-12-30-café-at-9-00-notes-abcdef.md",
	} {
		if got := FileName(day, title, id); got != want {
			t.Errorf("%q: got %q, want %q", title, got, want)
		}
	}
}
