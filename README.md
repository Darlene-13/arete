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
   | `SETUP_TOKEN` | A secret you make up, 16 characters or more: `openssl rand -base64 24` |

4. **Deploy**, then open `/setup`, enter the setup token and create your account. Only one account can ever exist. You can delete `SETUP_TOKEN` afterwards.

Every production deployment compiles the app, applies any new migrations, and only then goes live. If either step fails, the deployment fails and the version already online stays up. Previews never migrate.

## Run it locally

Needs Go 1.27, Docker and `make`.

```sh
make local      # http://localhost:3000
```

The setup token is `local-setup-token`. This uses a local database and ignores `.env`, so it never touches your live data. `make migrate` and `make run` do read `.env`; quote any value there that contains `&`.

| Command | Does |
| --- | --- |
| `make test` | All tests; the database ones need `TEST_DATABASE_URL` |
| `make generate` | Rebuild Go code after changing `queries/`, `migrations/` or `*.templ` |
| `make css` | Rebuild the stylesheet after changing `web/app.css` or classes (needs Node) |

Generated files are committed, so neither Vercel nor `go build` needs Node, sqlc or templ. CI fails if they are stale.

## What works, and what doesn't exist yet

**Working:** Command Centre, Journal (autosave, history, conflict handling), Chronicle (month, year, day, events, ratings), Goals with milestones, Tasks, Habits, Library, Learning Lab, Thinker's Room notes and quick capture, tags, connections, search, trash, settings, full export, installable app.

**Not built:** Opportunities, Vision, Leadership, Wealth, People, Review Room, image uploads, Google Sheets sync, Excel files, Apple Notes export, reminders sent to you, writing offline.

## More

- [How it is built, and why](docs/decisions.md)
- [Backups, restoring, password reset, troubleshooting](docs/operations.md)
