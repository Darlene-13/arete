package database_test

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/jackc/pgx/v5"

	"github.com/Darlene-13/arete"
	"github.com/Darlene-13/arete/internal/database"
	"github.com/Darlene-13/arete/internal/testdb"
)

func TestMigrateIsRepeatable(t *testing.T) {
	t.Parallel()
	u, ctx := testdb.URL(t), context.Background()
	v, applied, err := database.Migrate(ctx, u, arete.Migrations)
	if err != nil || !applied || v == 0 {
		t.Fatalf("first run: version %d, applied %v, err %v", v, applied, err)
	}
	again, applied, err := database.Migrate(ctx, u, arete.Migrations)
	if err != nil || applied || again != v {
		t.Fatalf("second run: version %d, applied %v, err %v", again, applied, err)
	}
}

func TestFailedMigrationRollsBackAndCanBeRetried(t *testing.T) {
	t.Parallel()
	u, ctx := testdb.URL(t), context.Background()
	file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	good := file("CREATE TABLE a (id int);")
	broken := fstest.MapFS{"migrations/000001_a.up.sql": good,
		"migrations/000002_b.up.sql": file("CREATE TABLE b (id int); SELECT nonsense;")}
	if _, _, err := database.Migrate(ctx, u, broken); err == nil || !strings.Contains(err.Error(), "rolled back") {
		t.Fatalf("want a rolled-back failure, got %v", err)
	}
	conn, err := pgx.Connect(ctx, u)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	var a, b bool
	if err := conn.QueryRow(ctx, "SELECT to_regclass('a') IS NOT NULL, to_regclass('b') IS NOT NULL").Scan(&a, &b); err != nil {
		t.Fatal(err)
	}
	if !a || b {
		t.Fatalf("after failure: a exists %v (want true), b exists %v (want false)", a, b)
	}
	fixed := fstest.MapFS{"migrations/000001_a.up.sql": good, "migrations/000002_b.up.sql": file("CREATE TABLE b (id int);")}
	if v, applied, err := database.Migrate(ctx, u, fixed); err != nil || !applied || v != 2 {
		t.Fatalf("retry: version %d, applied %v, err %v", v, applied, err)
	}
}

func TestDirectURL(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		env  map[string]string
		want string
	}{
		"explicit": {map[string]string{"DATABASE_URL": "postgres://p/x", "DATABASE_URL_UNPOOLED": "postgres://d/x"}, "postgres://d/x"},
		"neon pooled": {map[string]string{"DATABASE_URL": "postgresql://u:p%40w@ep-cool-1-pooler.c-2.us-east-1.aws.neon.tech/db?sslmode=require"},
			"postgresql://u:p%40w@ep-cool-1.c-2.us-east-1.aws.neon.tech/db?sslmode=require"},
		"other host is untouched": {map[string]string{"DATABASE_URL": "postgres://u:p@db-pooler.example.com:5432/x"}, "postgres://u:p@db-pooler.example.com:5432/x"},
	} {
		got, err := database.DirectURL(func(k string) string { return c.env[k] })
		if err != nil || got != c.want {
			t.Errorf("%s: got %q, %v; want %q", name, got, err, c.want)
		}
	}
	if _, err := database.DirectURL(func(string) string { return "" }); err == nil {
		t.Error("missing configuration must be an error")
	}
	if _, err := database.DirectURL(func(k string) string {
		if k == "DATABASE_URL" {
			return "postgres://u:hunter2@bad host/x"
		}
		return ""
	}); err == nil || strings.Contains(err.Error(), "hunter2") {
		t.Errorf("a malformed URL must fail without revealing the password, got %v", err)
	}
}
