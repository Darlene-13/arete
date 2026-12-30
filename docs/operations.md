# Operations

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

## When a deployment fails

Read the build log for the line starting `migrate:`.

| Message | What to do |
| --- | --- |
| `set DATABASE_URL` | The variable is missing for the Production environment |
| `failed and was rolled back` | Nothing changed in the database. Fix the migration and deploy again |
| `was interrupted earlier and its state is unknown` | The connection dropped mid-migration. Look at the database to see whether that migration's changes are there, then run `go run ./cmd/migrate -force N`, where N is the last migration that is fully applied |

## Logs

Logs hold route patterns, status codes and error types. They never hold titles, text, or search terms. Vercel's free plan keeps them for about an hour.
