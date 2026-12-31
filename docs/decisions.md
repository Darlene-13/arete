# Decisions

Each entry records what was chosen and what would change it.

**An ordinary Go server on Vercel, not one function per route.** The original brief assumed a normal Gin server could not run there. Vercel's `go` framework preset now builds `cmd/server` and forwards requests to it. The same binary runs on any host that can start a process, so leaving Vercel means changing no code. The Go runtime is marked Beta, which is the main hosting risk. Do not add a root `main.go` or `cmd/api/main.go`: Vercel would pick those first.

**No work after the response.** Vercel does not document background work for Go, so everything finishes inside the request.

**Layers.** Folders are named by role: `router`, `middleware`, `handlers`, `models`, `postgres`, `migrations`, `templates`, with one file per feature inside each. `models` holds the rules, and sqlc compiles `internal/postgres/queries/*.sql` to typed Go. Rules never live in handlers. There is no `external`, `workers`, queue or cache folder because nothing needs one yet; add `internal/workers` or `external` when something does.

**No global database handle.** The connection is passed to each model instead of living in a package variable, so every test can have its own database and run beside the others.

**One `entities` table underneath.** Anything that can be tagged, linked, searched or trashed has a row there, and its own table points back with a composite `(id, kind)` foreign key. That gives connections between any two things without a join table per pair.

**Days are dates, not timestamps.** A journal entry belongs to a civil day in the owner's timezone, with a configurable hour at which a new day begins. Timestamps are kept as well, but a day is never derived from one without that timezone.

**Writing is never silently overwritten.** Every save names the version it edited. A stale save is refused, and the owner chooses. Whatever gets replaced stays in the entry's history.

**Progress needs evidence.** Study time never raises a topic's level, and level 3 and above must say what shows it.

**Global Opportunities is described, not hand-built.** Countries, pathways, universities, programmes and funding are entries in `internal/models/global_sections.go`: a list of fields with their types, options and links. One table holds the records, one holds the links between them, and the same pages list, show, edit and compare all of them. A new field is one line. A new section is one entry plus its kind in a migration. Countries are records too, so adding one needs no code. Everything is loaded at once and sorted in memory, which suits one person's few thousand records; past that, move filtering into SQL.

**Money and claims are checked in Global Opportunities.** A programme counts as funded only when a full award is recorded against it. Funding can't be called anything but unverified without a source and a date, and an eligibility needs a reason. An overall score or a realism figure appears only when everything it depends on has been filled in.

**Finished tasks are kept, not moved.** Done is a view of tasks with a finish time, so undoing is clearing that time. Finishing a repeating task creates the next one, linked to it, and undoing removes that next one if it hasn’t been finished. Quick typing only reads days and times from the end of the line, so “Read The Day After Tomorrow with Amy” stays a title.

**Gym numbers are worked out from the sets, never stored.** Records, estimated maxes, weekly totals and “last time” all come from the logged sets, so correcting an old set corrects everything after it. Weights are whole grams and distances whole metres. The estimated max uses the Epley formula and ignores sets above 12 reps, where it becomes unreliable. Warm-ups never count.

**The focus timer runs in the browser and saves only finished time.** The clock, countdown and settings live on the device, so a session survives a reload and a lost connection. Each session carries its own ID, so sending it twice still counts it once. Focus time of a minute or more is saved even when a session is cut short.

**A new journal page is a draft until you press Done.** Autosave keeps the text either way, so closing the tab halfway leaves a draft rather than something that looks finished. Drafts are listed first in the Journal and in the Command Centre, and stay out of the main list until they’re done.

**Daily Stoic pages are journal entries.** They are a kind of entry, so autosave, history, search, export and the Chronicle work without new code. The Journal’s own list leaves them out unless you search or ask for that kind, so a daily practice doesn’t bury everything else. The book’s text is copyrighted and isn’t stored in the app; only the theme of each month is.

**No login in the app.** ARETÉ has one owner, so access is controlled in front of it, by Vercel Authentication set to All Deployments. The app cannot detect whether that is on. On any other host, put it behind an equivalent such as a VPN or an authenticating proxy. Unless `APP_ENV=production`, which only the Vercel build sets by default, it listens only on this computer. Another host must set that itself. Cross-site requests are still refused by the standard library's origin check.

**A strict content security policy.** No inline scripts or styles, and nothing loaded from other sites. This is why there is no Alpine.js, which needs a looser policy or a special build. htmx and one small script were enough.

**Private pages are never cached on the device.** The service worker keeps only the offline notice. Offline writing needs its own conflict design and local encryption questions answered first, so it is not faked.

**Forward-only migrations.** Each file is applied in one transaction. There are no down files: undoing a change to real data is a new migration, or a restore. Files must not contain `BEGIN` or `COMMIT`.

**Migrations must suit the old code too.** They run while the previous version is still serving, so remove a column only in a deployment after the one that stopped using it.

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

**Vision board pictures live in Postgres.** Vercel keeps no files between requests and a public file store would put private pictures at a guessable address. The browser shrinks each picture to 1,600 pixels and re-saves it as a JPEG before sending, which also drops the location a phone hides in its photos. The board holds 30 pictures of at most 3 MB. Only your own browser may cache them.

**Pins are copied, not embedded.** Pasting a Pinterest link asks Pinterest’s public oEmbed address for that pin’s picture once and saves a copy, so opening the board never tells Pinterest anything and a deleted pin stays on the board. Only the pin’s number is taken from the link, and only Pinterest’s own hosts are contacted.
