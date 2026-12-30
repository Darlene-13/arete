# Operations

## Backups

Neon's free plan keeps only a few hours of restore history and makes no scheduled backups, so make your own. Two kinds, for two purposes:

- **Settings, Download everything** gives a zip of readable files: Markdown for the journal, JSON Lines for all records. It is for keeping and moving your data. The app cannot import it.
- **`scripts/backup.sh`** writes a complete database copy that can be restored. It needs `pg_dump` 18.

```sh
DATABASE_URL_UNPOOLED='postgresql://...' scripts/backup.sh
```

Neither file is encrypted. Keep them somewhere private, and never in this repository, which is public.

## Restoring

Restore into a **new, empty** database, check it, then point Vercel at it. Never restore over the live one.

```sh
pg_restore --no-owner --no-acl --exit-on-error --single-transaction \
  -d 'postgresql://...new-empty-database...' backups/arete-DATE.dump
```

Then change `DATABASE_URL` and `DATABASE_URL_UNPOOLED` in Vercel and redeploy.

## Forgotten password

```sh
DATABASE_URL='postgresql://...' go run ./cmd/admin reset-password you@example.com
```

It asks for the new password and signs out every device.

## When a deployment fails

Read the build log for the line starting `migrate:`.

| Message | What to do |
| --- | --- |
| `set DATABASE_URL` | The variable is missing for the Production environment |
| `failed and was rolled back` | Nothing changed in the database. Fix the migration and deploy again |
| `was interrupted earlier and its state is unknown` | The connection dropped mid-migration. Look at the database to see whether that migration's changes are there, then run `go run ./cmd/migrate -force N`, where N is the last migration that is fully applied |

## Logs

Logs hold route patterns, status codes and error types. They never hold titles, text, search terms or passwords. Vercel's free plan keeps them for about an hour.
