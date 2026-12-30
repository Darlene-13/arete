# ARETÉ

*The art of becoming.* A private, single-owner personal headquarters: journal, life chronicle, goals, library and learning, connected to each other.

Go, Gin, PostgreSQL 18, server-rendered HTML with a little htmx. One binary, no JavaScript framework.

## Put it online (Vercel and Neon)

1. **Database.** Create a [Neon](https://neon.com) project: Postgres 18, region **AWS US East 1 (N. Virginia)**, to sit beside Vercel's `iad1`.
2. **Import** this repository in Vercel. `vercel.json` already holds the build settings; change nothing.
3. **Environment variables.** Add these for the **Production** environment only, so preview deployments can never reach your real data:

   | Name | Value |
   | --- | --- |
   | `DATABASE_URL` | Neon's *pooled* connection string (the host contains `-pooler`) |
   | `DATABASE_URL_UNPOOLED` | Neon's *direct* connection string, used for migrations |

4. **Lock the site before writing anything.** In Vercel open the project's Settings, Deployment Protection, turn on **Vercel Authentication** and choose **All Deployments**. The default, Standard Protection, leaves the live address open to everyone. ARETÉ has no login of its own, so this setting is the only thing keeping your journal private.
5. **Deploy**, then open the address in a private browser window. It must ask you to log in to Vercel. If it shows ARETÉ, step 4 is not done.
6. Open **Settings** in ARETÉ and enter your name and timezone.

Every production deployment compiles the app, applies any new migrations, and only then goes live. If either step fails, the deployment fails and the version already online stays up. Previews never migrate.

## Run it locally

Needs Go 1.27, Docker and `make`.

```sh
make local      # http://localhost:3000
```

This uses a local database whatever `.env` says, so it never touches your live data.

**`make run`, `make migrate` and plain `go run ./cmd/...` load `.env`.** If that holds your Neon address, they work on your live data. The server answers only on this computer unless `APP_ENV=production`, which the Vercel build sets for you.

| Command | Does |
| --- | --- |
| `make test` | All tests; the database ones need `TEST_DATABASE_URL` |
| `make generate` | Rebuild Go code after changing SQL in `internal/postgres/queries/`, `internal/migrations/sql/` or any `*.templ` |
| `make lint` | golangci-lint, with the rules in `.golangci.yml` |
| `make css` | Rebuild the stylesheet after changing `web/app.css` or classes (needs Node) |

Generated files are committed, so neither Vercel nor `go build` needs Node, sqlc or templ. CI fails if they are stale. To check formatting and vet on every commit: `pre-commit install`.

## How a request flows

```mermaid
flowchart LR
    browser["Browser"] --> router["router<br/>URL to handler"]
    router --> middleware["middleware<br/>headers, origin check, owner"]
    middleware --> handlers["handlers<br/>read the form, choose the page"]
    handlers --> models["models<br/>rules and saving"]
    models --> postgres[("postgres<br/>typed queries")]
    handlers --> templates["templates<br/>HTML"]
```

Every feature follows the same path, and `goals` is a good one to copy:

1. **Route** in `internal/router/router.go`.
2. **Handler** in `internal/handlers/goals.go`. It reads the form and picks the page. It holds no rules and no SQL.
3. **Model** in `internal/models/goals.go`. It checks the rules and saves.
4. **Query** in `internal/postgres/queries/goals.sql`, compiled to Go by `make generate`.
5. **Page** in `internal/templates/goals.templ`.

| Folder | Holds |
| --- | --- |
| `cmd/server`, `cmd/migrate` | The two programs |
| `internal/env`, `internal/config` | Environment variables, and the settings built from them |
| `internal/router`, `internal/middleware`, `internal/handlers` | Everything about HTTP |
| `internal/models` | One file per feature: rules and saving |
| `internal/postgres`, `internal/migrations` | Connection, queries, schema changes |
| `internal/templates` | Pages |
| `internal/civil`, `internal/fault`, `internal/markdown` | Dates, errors, safe text formatting |
| `internal/testsupport` | A fresh database for each test |
| `public`, `web` | Files served as they are, and the stylesheet's source |

## What works, and what doesn't exist yet

**Working:** Command Centre, Journal (autosave, history, conflict handling), Chronicle (month, year, day, events, ratings), Goals with milestones, Tasks, Habits, Library, Learning Lab, Thinker's Room notes and quick capture, tags, connections, search, trash, settings, full export, installable app.

**Not built:** Opportunities, Vision, Leadership, Wealth, People, Review Room, image uploads, Google Sheets sync, Excel files, Apple Notes export, reminders sent to you, writing offline.

## More

- [How it is built, and why](docs/decisions.md)
- [Backups, restoring, troubleshooting](docs/operations.md)
