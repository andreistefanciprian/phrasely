# Railway to Cloud SQL migration

This runbook provisions and validates Cloud SQL without cutting production
over. Railway remains the authoritative writable database until a separately
approved maintenance window.

## Target

- PostgreSQL 18, matching Railway's
  `ghcr.io/railwayapp-templates/postgres-ssl:18` source
- Cloud SQL Enterprise, zonal `db-g1-small`
- private IPv4 only on the existing Phrasely VPC
- 10 GiB SSD with automatic growth
- daily backups, 14 retained backups, and seven days of point-in-time recovery
- Terraform and Cloud SQL API deletion protection

The shared-core tier is intentionally proportional to the current two-user
workload and is not covered by the Cloud SQL SLA. Increase the Terraform
`tier` if CPU or memory pressure is sustained; changing it restarts the
instance. Change `availability_type` to `REGIONAL` only when the additional
availability justifies roughly doubling the instance compute cost.

## Safety boundary

Two Secret Manager containers serve different purposes:

- `api-database-url` remains the Railway production URL until final cutover.
- `api-cloud-sql-validation-database-url` contains the rehearsal target URL.

Never put the rehearsal URL into `api-database-url`. Because the Cloud Run API
currently consumes its secret's `latest` version, a newly started instance
could otherwise begin writing to Cloud SQL while existing instances still
write to Railway.

Terraform manages neither database credentials nor secret versions. Passwords
must not appear in `.tfvars`, plans, state, command arguments, or this document.

## Provision

Apply `google/private-networking` first. Configure and review the Cloud SQL
root as described in its README:

```sh
cd infra/terraform
make init  TF_TARGET=google/cloud-sql
make check TF_TARGET=google/cloud-sql
make plan  TF_TARGET=google/cloud-sql
```

Before apply, confirm the plan contains:

- `POSTGRES_18` and `ENTERPRISE`
- `db-g1-small` and `ZONAL`
- no public IPv4 address
- the existing network ID from `google/private-networking`
- backups, point-in-time recovery, automatic storage growth, and both deletion
  protections
- no `google_sql_user` or secret-version resource

Apply only after plan and cost approval. Record the outputs without putting
them in source control:

```sh
make apply  TF_TARGET=google/cloud-sql
make output TF_TARGET=google/cloud-sql
```

## Create the validation credential

Generate a high-entropy password in a trusted operator shell. Connect through
the private administration path and create a dedicated rehearsal login and
database. Use separate names so cleanup cannot affect the future production
database or login:

```sql
CREATE ROLE phrasely_restore_test LOGIN PASSWORD '<GENERATED-PASSWORD>';
CREATE DATABASE phrasely_restore_test OWNER phrasely_restore_test;
GRANT cloudsqlsuperuser TO phrasely_restore_test;
```

Do not put the password directly in a shell command. Enter it through the SQL
client's protected prompt or another input mechanism that does not retain it
in shell history.

The `cloudsqlsuperuser` membership is temporary and exists only so the restore
can create the `pgcrypto`, `pg_trgm`, and `vector` extensions contained in the
dump. The rehearsal role owns its database, so objects restored with
`--no-owner` belong to that role. This preserves the DDL permissions required
by Goose migrations without leaving the application credential with a Cloud
SQL administrative role.

Build the validation URL with the private IP output. It must select the
restore-test database, not the empty future production database:

```text
postgresql://phrasely_restore_test:<URL-ENCODED-PASSWORD>@<PRIVATE-IP>:5432/phrasely_restore_test?sslmode=require
```

Upload that URL over stdin so it does not enter shell history:

```sh
printf '%s' "$CLOUD_SQL_VALIDATION_DATABASE_URL" | \
  gcloud secrets versions add api-cloud-sql-validation-database-url \
  --data-file=-
```

Clear the shell variable afterward. Do not grant the production API runtime
access to this validation secret and do not modify `api-database-url`. Keep the
administrative credential separate; it must not be used by the app or stored
in the application secret.

## Create the Railway backup

Use PostgreSQL 18 client tools through the existing backup script:

```sh
ENV_FILE=.env.backup.railway ./scripts/db-backup.sh check
ENV_FILE=.env.backup.railway ./scripts/db-backup.sh backup
```

Protect the resulting custom-format dump as production data. Record its SHA-256
digest and retain it until the restore has been verified.

## Restore rehearsal

The target has private IP only. Run `pg_restore` from a short-lived utility VM
inside the application VPC, reached through IAP and with no public IP. Stream
the dump to the VM instead of committing it or leaving it in a storage bucket.
The utility VM needs PostgreSQL 18 client tools but does not need a PostgreSQL
server.

Restore into `phrasely_restore_test`, never the future production `phrasely`
database. Run `pg_restore` as the rehearsal role. The administrator has already
installed the extensions; the rehearsal role creates and owns the restored
application objects:

```sh
pg_restore \
  --exit-on-error \
  --no-owner \
  --no-privileges \
  --dbname="$CLOUD_SQL_VALIDATION_DATABASE_URL" \
  /path/to/phrasely.dump
```

Immediately revoke the elevated membership as the Cloud SQL administrator:

```sql
REVOKE cloudsqlsuperuser FROM phrasely_restore_test;
```

Verify that the role owns its database and restored objects but is no longer a
member of `cloudsqlsuperuser`:

```sql
SELECT datname, pg_get_userbyid(datdba) AS owner
FROM pg_database
WHERE datname = 'phrasely_restore_test';

SELECT pg_has_role(
  'phrasely_restore_test',
  'cloudsqlsuperuser',
  'MEMBER'
) AS still_elevated;
```

`owner` must be `phrasely_restore_test` and `still_elevated` must be false.
Because the role owns its database and restored schema objects, no blanket
grants to `PUBLIC` are required. Verify an application read and a Goose
migration status check with the same validation URL. No grants on the future
production `phrasely` database are made during this rehearsal.

After verification, connect to another database as the Cloud SQL administrator
and clean up explicitly:

```sql
REVOKE CONNECT ON DATABASE phrasely_restore_test FROM PUBLIC;
SELECT pg_terminate_backend(pid)
FROM pg_stat_activity
WHERE datname = 'phrasely_restore_test'
  AND pid <> pg_backend_pid();
DROP DATABASE phrasely_restore_test;
DROP ROLE phrasely_restore_test;
```

Destroy the utility VM and confirm no dump remains on it. Disable the validation
secret version after the rehearsal so a stale credential is not presented as
usable.

## Verify the rehearsal

Capture results without recording credentials or user content:

```sql
SELECT extname, extversion
FROM pg_extension
WHERE extname IN ('pgcrypto', 'pg_trgm', 'vector')
ORDER BY extname;

SELECT version_id, is_applied
FROM goose_db_version
ORDER BY id DESC
LIMIT 5;

SELECT
  (SELECT count(*) FROM users) AS users,
  (SELECT count(*) FROM phrases) AS phrases,
  (SELECT count(*) FROM oauth_clients) AS oauth_clients;

SELECT indexname
FROM pg_indexes
WHERE tablename = 'phrases'
ORDER BY indexname;
```

Compare table counts with Railway, confirm all migrations are applied, confirm
`pgcrypto`, `pg_trgm`, and `vector` exist, and confirm the phrase embedding
HNSW index is present. Run a representative semantic-search query and an
application read against the restored database from a non-production process.

The rehearsal is complete only after these checks pass and cleanup is
confirmed. It does not authorize a production cutover.

## Final cutover

Schedule and approve this separately:

1. Announce maintenance and disable application writes.
2. Wait for in-flight requests and the phrase-digest worker to finish.
3. Take a final Railway dump and record its checksum and row counts.
4. Restore into the empty Cloud SQL `phrasely` database.
5. Repeat all verification checks.
6. Add the verified Cloud SQL URL as a new `api-database-url` version.
7. Deploy the API networking/configuration change and force a controlled
   revision rollout.
8. Verify magic links, phrase CRUD, semantic search, OAuth, and phrase digest.
9. Keep Railway intact and non-writable for the agreed rollback window.

Do not allow Railway and Cloud SQL to operate as independent writable primaries.

## Rollback

Rollback is appropriate if restore verification fails, Cloud SQL is
unreachable, migrations fail, or critical application checks fail before new
writes are accepted on Cloud SQL. Restore API configuration to the known-good
Railway secret version and revision, confirm Railway is writable, then reopen
traffic.

If Cloud SQL has accepted writes, stop traffic before deciding how to preserve
or reconcile them. Do not point the application back to Railway and discard
those writes implicitly. Keep the Cloud SQL instance and Railway database until
the rollback decision and data handling have been reviewed.
