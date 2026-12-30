# Decisions

Each entry records what was chosen and what would change it.

**An ordinary Go server on Vercel, not one function per route.** The original brief assumed a normal Gin server could not run there. Vercel's `go` framework preset now builds `cmd/server` and forwards requests to it. The same binary runs on any host that can start a process, so leaving Vercel means changing no code. The Go runtime is marked Beta, which is the main hosting risk. Do not add a root `main.go` or `cmd/api/main.go`: Vercel would pick those first.

**No work after the response.** Vercel does not document background work for Go, so everything finishes inside the request.

**Layers.** `cmd` starts things. `internal/web` reads requests and renders pages. `internal/{journal,goals,library,learning,chronicle,notes,entity,owner}` hold the rules. `queries/*.sql` is compiled to typed Go by sqlc. Rules never live in handlers.

**One `entities` table underneath.** Anything that can be tagged, linked, searched or trashed has a row there, and its own table points back with a composite `(id, kind)` foreign key. That gives connections between any two things without a join table per pair.

**Days are dates, not timestamps.** A journal entry belongs to a civil day in the owner's timezone, with a configurable hour at which a new day begins. Timestamps are kept as well, but a day is never derived from one without that timezone.

**Writing is never silently overwritten.** Every save names the version it edited. A stale save is refused, and the owner chooses. Whatever gets replaced stays in the entry's history.

**Progress needs evidence.** Study time never raises a topic's level, and level 3 and above must say what shows it.

**No login in the app.** ARETÉ has one owner, so access is controlled in front of it, by Vercel Authentication set to All Deployments. The app cannot detect whether that is on. On any other host, put it behind an equivalent such as a VPN or an authenticating proxy. In development it listens only on this computer. Cross-site requests are still refused by the standard library's origin check.

**A strict content security policy.** No inline scripts or styles, and nothing loaded from other sites. This is why there is no Alpine.js, which needs a looser policy or a special build. htmx and one small script were enough.

**Private pages are never cached on the device.** The service worker keeps only the offline notice. Offline writing needs its own conflict design and local encryption questions answered first, so it is not faked.

**Forward-only migrations.** Each file is applied in one transaction. There are no down files: undoing a change to real data is a new migration, or a restore. Files must not contain `BEGIN` or `COMMIT`.

**Migrations must suit the old code too.** They run while the previous version is still serving, so remove a column only in a deployment after the one that stopped using it.
