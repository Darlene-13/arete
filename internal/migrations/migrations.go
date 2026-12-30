package migrations

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"strings"
	"time"

	"github.com/golang-migrate/migrate/v4"
	migratedb "github.com/golang-migrate/migrate/v4/database"
	migratepgx "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
)

//go:embed sql/*.sql
var Files embed.FS

func DirectURL(getenv func(string) string) (string, error) {
	if u := getenv("DATABASE_URL_UNPOOLED"); u != "" {
		return u, nil
	}
	raw := getenv("DATABASE_URL")
	if raw == "" {
		return "", errors.New("set DATABASE_URL (and DATABASE_URL_UNPOOLED if it points at a connection pooler)")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", errors.New("DATABASE_URL is not a valid URL")
	}
	if label, rest, ok := strings.Cut(u.Host, "."); ok && strings.HasSuffix(u.Hostname(), ".neon.tech") {
		u.Host = strings.TrimSuffix(label, "-pooler") + "." + rest
	}
	return u.String(), nil
}

func Migrate(ctx context.Context, url string, files fs.FS) (version uint, applied bool, err error) {
	conn, err := sql.Open("pgx", url)
	if err != nil {
		return 0, false, fmt.Errorf("open database: %w", err)
	}
	defer conn.Close()

	pingCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	var server int
	if err := conn.QueryRowContext(pingCtx, "SELECT current_setting('server_version_num')::int").Scan(&server); err != nil {
		return 0, false, fmt.Errorf("connect to database: %w", err)
	}
	if server < 180000 {
		return 0, false, fmt.Errorf("ARETÉ needs PostgreSQL 18 or newer (it uses uuidv7); this server reports %d", server/10000)
	}

	src, err := iofs.New(files, "sql")
	if err != nil {
		return 0, false, fmt.Errorf("read migrations: %w", err)
	}
	driver, err := migratepgx.WithInstance(conn, &migratepgx.Config{})
	if err != nil {
		return 0, false, fmt.Errorf("prepare migrations: %w", err)
	}
	m, err := migrate.NewWithInstance("iofs", src, "pgx5", driver)
	if err != nil {
		return 0, false, fmt.Errorf("prepare migrations: %w", err)
	}
	defer m.Close()

	upErr := m.Up()
	if upErr != nil && !errors.Is(upErr, migrate.ErrNoChange) {
		return 0, false, explain(m, src, upErr)
	}
	v, _, err := m.Version()
	return v, upErr == nil, err
}

func explain(m *migrate.Migrate, src interface {
	Prev(uint) (uint, error)
}, cause error) error {
	var dirty migrate.ErrDirty
	if errors.As(cause, &dirty) {
		return fmt.Errorf("migration %d was interrupted earlier and its state is unknown; check the schema, then run `migrate -force <version>`: %w", dirty.Version, cause)
	}
	var pgErr *pgconn.PgError
	var dbErr migratedb.Error
	reported := errors.As(cause, &pgErr) || (errors.As(cause, &dbErr) && errors.As(dbErr.OrigErr, &pgErr))
	if v, isDirty, err := m.Version(); err == nil && isDirty && reported {
		prev := -1
		if p, err := src.Prev(v); err == nil {
			prev = int(p)
		}
		if err := m.Force(prev); err != nil {
			return fmt.Errorf("migration %d failed (%w) and its mark could not be cleared: %v", v, cause, err)
		}
		return fmt.Errorf("migration %d failed and was rolled back: %w", v, cause)
	}
	return fmt.Errorf("apply migrations: %w", cause)
}

func Force(url string, files fs.FS, version int) error {
	conn, err := sql.Open("pgx", url)
	if err != nil {
		return err
	}
	defer conn.Close()
	src, err := iofs.New(files, "sql")
	if err != nil {
		return err
	}
	driver, err := migratepgx.WithInstance(conn, &migratepgx.Config{})
	if err != nil {
		return err
	}
	m, err := migrate.NewWithInstance("iofs", src, "pgx5", driver)
	if err != nil {
		return err
	}
	defer m.Close()
	return m.Force(version)
}
