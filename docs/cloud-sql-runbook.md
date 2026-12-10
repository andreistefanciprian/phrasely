# Cloud SQL runbook

Use this runbook to connect to production Cloud SQL through Cloudflare WARP,
run reports, create logical backups, and rotate the database secret. See
[`cloudflare-tunnel.md`](cloudflare-tunnel.md) for network architecture.

## Connect

Prerequisites:

- WARP is connected and the Phrasely tunnel is healthy.
- Use a database role appropriate to the task.
- Run PostgreSQL tools only in disposable `postgres:18` containers.
- Use `sslmode=require` for direct Cloud SQL connections.

Test the route from the host:

```sh
nc -vz <cloud-sql-private-ip> 5432
```

Connect without putting the password in shell history:

```sh
docker run --rm -it --log-driver=none postgres:18 \
  psql --password \
  "host=<cloud-sql-private-ip> port=5432 dbname=phrasely user=<database-role> sslmode=require"
```

WARP provides reachability only; PostgreSQL still requires credentials and
TLS. If WARP or the tunnel is unavailable, restore it before database work.

## Reports

Prefer a read-only role. With the application role, use a read-only transaction:

```sql
BEGIN TRANSACTION READ ONLY;

SELECT COUNT(*) AS total_users FROM users;

SELECT u.email, COUNT(p.id) AS phrase_count
FROM users AS u
LEFT JOIN phrases AS p ON p.user_id = u.id
GROUP BY u.id, u.email
ORDER BY phrase_count DESC, u.email;

SELECT COUNT(*) AS waitlist_users FROM waitlist_signups;

SELECT
  (SELECT COUNT(*) FROM users) AS total_users,
  (SELECT COUNT(*) FROM phrases) AS total_phrases,
  (SELECT COUNT(*) FROM waitlist_signups) AS waitlist_users;

COMMIT;
```

The per-user output contains production email addresses. Keep it out of tickets,
logs, and documentation.

## Back up

The backup script runs `psql` and `pg_dump` in `postgres:18` and creates a
custom-format logical dump.

```sh
cp .env.backup.example .env.backup.cloud-sql
chmod 600 .env.backup.cloud-sql
```

Set the ignored file to:

```sh
DATABASE_URL='postgresql://<database-role>:<url-encoded-password>@<cloud-sql-private-ip>:5432/phrasely?sslmode=require'
BACKUP_DIR='./backups'   # optional
PGCONNECT_TIMEOUT=10     # optional
```

Then run:

```sh
ENV_FILE=.env.backup.cloud-sql ./scripts/db-backup.sh check
ENV_FILE=.env.backup.cloud-sql ./scripts/db-backup.sh backup
```

Dumps are written to `backups/` with owner-only permissions. They are not
encrypted or automatically pruned and do not include cluster-wide roles. Treat
the environment file and dumps as sensitive production data.

## Rotate the database secret

Pause Phrase Digest, add the new `api-database-url` version through stdin, and
record only the returned version number:

```sh
set +x
printf '%s' "$CLOUD_SQL_DATABASE_URL" | \
  gcloud secrets versions add api-database-url \
    --project="$GCP_PROJECT_ID" --data-file=-
unset CLOUD_SQL_DATABASE_URL
```

Update the API's ignored numeric secret-version pin, review/apply its Terraform
plan, and verify the new revision. Do not disable the previous version until
the API and Phrase Digest have been verified; then restore Scheduler.
