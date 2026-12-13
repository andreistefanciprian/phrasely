# Phrase Digest

A one-shot Go binary (`backend/cmd/send-phrase-digest`) that emails each opted-in
user one random phrase from their collection. Cloud Scheduler is the production
scheduler. It invokes the Cloud Run Job daily at 8:30 AM Adelaide time; the
Scheduler is the only production trigger.

## Architecture

```
Cloud Scheduler (`30 8 * * *`, `Australia/Adelaide`)
        │
        ▼
┌─────────────────────┐
│  phrase-digest      │  ← one-shot container, exits after run
│  (cron worker)      │
└────────┬────────────┘
         │ pgx (private network)
         ▼
   PostgreSQL ──── digest_preferences table
                   users table

         │ HTTPS
         ▼
   Resend API  ──── delivers email to user
```

The worker has no HTTP server and no port. It connects directly to Postgres (same
`DATABASE_URL` as the API), does its work, and exits. The API is the only binary that
runs goose migrations — the worker assumes the schema is already up to date.

## How it works

1. Reads `DATABASE_URL`, `BASE_URL`, `RESEND_API_KEY`, and `EMAIL_FROM` from
   env. `BASE_URL` is the validated frontend origin used for the phrase and
   settings links in each email.
2. Calls `ListDigestRecipients` — fetches all users whose `frequency != 'disabled'`.
3. For each recipient, calls `isDue`:
   - `last_sent_at IS NULL` → always due (first send).
   - `now - last_sent_at >= threshold` → due (threshold: daily=23h45m, weekly≈7d, monthly≈30d).
   - The 15-minute grace window on each threshold absorbs scheduler timing jitter.
4. For due recipients, picks one random phrase via `GetRandomPhrases`.
5. Sends the email via Resend (or logs to stdout in dev).
6. Writes `last_sent_at = now` to `digest_preferences`.

The worker no longer enforces a fixed UTC hour in code. The active external
scheduler is the source of truth for when runs happen; the worker only decides
who is due based on `last_sent_at` and frequency thresholds.

## User settings

Users opt in via **Settings → Phrase Digest** in the frontend. The preference is stored
in `digest_preferences`:

| Column | Type | Notes |
|---|---|---|
| `user_id` | UUID PK | FK → `users(id)` ON DELETE CASCADE |
| `frequency` | TEXT | `daily`, `weekly`, `monthly`, `disabled` (default) |
| `last_sent_at` | TIMESTAMPTZ | NULL until first send |
| `created_at` / `updated_at` | TIMESTAMPTZ | auto-managed by trigger |

The `frequency` column has a `CHECK` constraint — only the four valid values are accepted
at the DB level. The API handler (`GET/POST /api/v1/settings/email`) enforces the same
set so clients get a clean 400 rather than a constraint error.

## Email

- **No phrases** → user is skipped silently (Debug log). `last_sent_at` is NOT updated,
  so the worker will try again the next day.
- **One phrase** → subject: `"Your phrase for today: {headword}"`; phrases with
  multiple headwords join them with ` • `.
- **Dark mode** → supporting email clients use the recipient's system preference;
  the light palette remains the fallback for other clients.
- **RESEND_API_KEY unset** → falls back to `LogSender`, which logs the recipient and headwords to stdout (not the full phrase text).
  Useful for local dev and CI.

## Local development

```bash
# Spin up all services
docker compose up --build

# Trigger the worker manually
docker compose run --rm phrase-digest
```

To test immediately, run the worker manually with `docker compose run --rm phrase-digest`.

Without `RESEND_API_KEY` set in `.env`, emails are logged to stdout — no real sends occur.

## Cloud Run deployment

The existing image runs as a Cloud Run Job without changing its one-shot
behavior. The Job has one task, no retries, no HTTP server, no serving
URL, and no load-balancer or DNS resources.

- `phrase-digest-run` is the dedicated runtime identity.
- It can read only `api-database-url` and `api-resend-api-key`.
- `EMAIL_FROM` and `LOG_LEVEL` are plain Job environment variables.
- Direct VPC egress for private ranges lets the Job reach private-IP Cloud SQL
  while public Resend requests use normal internet egress.
- A separate `phrase-digest-scheduler` identity can invoke only this Job.
- The Cloud Scheduler trigger is controlled by `scheduler_paused`. Production
  sets it to `false`; the variable defaults to `true` for safe provisioning.

The worker and API deliberately share the database secret. The API pins numeric
version `3`; the Job resolves the latest enabled version when it starts.

Backend releases publish `phrase-digest:<backend-version>` and update the
existing Job to that image. Deployment does not execute the Job because an
execution can send real email. See the
[`cloud-run-phrase-digest` runbook](../infra/terraform/google/cloud-run-phrase-digest/README.md)
for provisioning, manual execution, and delivery verification.

Manual execution can send real email and always requires explicit confirmation.
For a future scheduler replacement, disable the active scheduler, perform a
separately confirmed manual execution, and review the Terraform plan before
enabling its replacement. Never enable two production schedulers together.
