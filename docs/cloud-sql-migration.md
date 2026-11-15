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
CREATE ROLE phrasely_restore_test LOGIN;
```

Run the interactive password command by itself and complete both prompts before
pasting more SQL:

```text
\password phrasely_restore_test
```

Then run:

```sql
GRANT phrasely_restore_test TO postgres;
CREATE DATABASE phrasely_restore_test OWNER phrasely_restore_test;
REVOKE phrasely_restore_test FROM postgres;
GRANT cloudsqlsuperuser TO phrasely_restore_test;
```

Do not put the password directly in a shell command. Enter it through the SQL
client's protected prompt or another input mechanism that does not retain it
in shell history. Do not paste `\password` together with following SQL: `psql`
can consume queued pasted text as extra meta-command arguments.

Cloud SQL's `postgres` administrator is not a true PostgreSQL superuser.
PostgreSQL requires a database creator to be able to `SET ROLE` to the named
owner, so the first grant provides that membership only during database
creation and the following revoke removes it immediately.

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

In zsh, capture and URL-encode the password without echoing it:

```sh
read -r -s 'CLOUD_SQL_VALIDATION_PASSWORD?Rehearsal database password: '
printf '\n'

CLOUD_SQL_VALIDATION_PASSWORD_ENCODED="$(
  jq -nr --arg value "$CLOUD_SQL_VALIDATION_PASSWORD" '$value|@uri'
)"

CLOUD_SQL_VALIDATION_DATABASE_URL="postgresql://phrasely_restore_test:${CLOUD_SQL_VALIDATION_PASSWORD_ENCODED}@<PRIVATE-IP>:5432/phrasely_restore_test?sslmode=require"
```

Upload the URL over stdin so it does not enter shell history:

```sh
printf '%s' "$CLOUD_SQL_VALIDATION_DATABASE_URL" | \
  gcloud secrets versions add api-cloud-sql-validation-database-url \
  --data-file=-
```

Clear the shell variable afterward. Do not grant the production API runtime
access to this validation secret and do not modify `api-database-url`. Keep the
administrative credential separate; it must not be used by the app or stored
in the application secret.

```sh
unset CLOUD_SQL_VALIDATION_DATABASE_URL
unset CLOUD_SQL_VALIDATION_PASSWORD_ENCODED
unset CLOUD_SQL_VALIDATION_PASSWORD
```

## Create the Railway backup

Use PostgreSQL 18 client tools through the existing backup script:

```sh
ENV_FILE=.env.backup.railway ./scripts/db-backup.sh check
ENV_FILE=.env.backup.railway ./scripts/db-backup.sh backup
```

Protect the resulting custom-format dump as production data. Record its SHA-256
digest and retain it until the restore has been verified.

## Restore rehearsal

The target has private IP only. Create a short-lived `e2-micro` bastion inside
the application VPC with no public IP, service account, API scopes, or durable
data. Allow SSH only from the IAP TCP range `35.235.240.0/20` and only to the
bastion's dedicated network tag:

```sh
export GCP_PROJECT_ID='project-56445743-0b27-40c3-bfe'
export GCP_ZONE='australia-southeast1-a'
export VPC_NETWORK='phrasely'
export VPC_SUBNET='phrasely-app'
export RESTORE_VM='phrasely-restore-bastion'
export RESTORE_TAG='phrasely-restore-bastion'
export RESTORE_FIREWALL='phrasely-restore-iap-ssh'
export LOCAL_PORT='15432'
export CLOUD_SQL_PRIVATE_IP='<CURRENT_CLOUD_SQL_PRIVATE_IP>'

gcloud compute firewall-rules create "$RESTORE_FIREWALL" \
  --project="$GCP_PROJECT_ID" \
  --network="$VPC_NETWORK" \
  --direction=INGRESS \
  --action=ALLOW \
  --rules=tcp:22 \
  --source-ranges=35.235.240.0/20 \
  --target-tags="$RESTORE_TAG" \
  --description='Temporary IAP SSH access for a Cloud SQL restore'

gcloud compute instances create "$RESTORE_VM" \
  --project="$GCP_PROJECT_ID" \
  --zone="$GCP_ZONE" \
  --machine-type=e2-micro \
  --network="$VPC_NETWORK" \
  --subnet="$VPC_SUBNET" \
  --no-address \
  --no-service-account \
  --no-scopes \
  --tags="$RESTORE_TAG" \
  --image-family=debian-12 \
  --image-project=debian-cloud \
  --boot-disk-type=pd-balanced \
  --boot-disk-size=10GB \
  --labels=purpose=cloud-sql-restore
```

Open the tunnel in a dedicated terminal and leave it running:

```sh
gcloud compute ssh "$RESTORE_VM" \
  --project="$GCP_PROJECT_ID" \
  --zone="$GCP_ZONE" \
  --tunnel-through-iap \
  --ssh-flag='-N' \
  --ssh-flag="-L 127.0.0.1:${LOCAL_PORT}:${CLOUD_SQL_PRIVATE_IP}:5432"
```

There must be a space after `-L`, not `-L=`. The latter makes SSH interpret the
bind host as `=127.0.0.1` and fail. Keep the tunnel terminal open.

Run PostgreSQL 18 client tools locally in disposable Docker containers and
connect to `host.docker.internal:$LOCAL_PORT`. The dump stays on the operator's
machine and is mounted read-only into the restore container; it is never copied
to the bastion or a storage bucket.

Restore into `phrasely_restore_test`, never the future production `phrasely`
database. Run `pg_restore` as the temporarily elevated rehearsal role so it can
recreate the supported extensions and own all restored application objects:

```sh
docker run --rm -it --log-driver=none \
  --mount "type=bind,source=$RESTORE_DUMP,target=/backup.dump,readonly" \
  postgres:18 \
  pg_restore \
  --exit-on-error \
  --no-owner \
  --no-privileges \
  --host=host.docker.internal \
  --port="$LOCAL_PORT" \
  --username=phrasely_restore_test \
  --dbname=phrasely_restore_test \
  --password \
  /backup.dump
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
migration status check as the rehearsal role through the tunnel. No grants on
the future production `phrasely` database are made during this rehearsal.

After verification, exit the rehearsal-role session and connect as `postgres`
to the separate `postgres` database. Verify `current_user` and
`current_database()` both return `postgres` before cleanup. Do not clean up as
`phrasely_restore_test` or while connected to that database.

```sql
SELECT pg_has_role(
  'phrasely_restore_test',
  'cloudsqlsuperuser',
  'MEMBER'
) AS still_elevated;
ALTER ROLE phrasely_restore_test NOLOGIN;
REVOKE CONNECT ON DATABASE phrasely_restore_test FROM PUBLIC;
SELECT pg_terminate_backend(pid)
FROM pg_stat_activity
WHERE datname = 'phrasely_restore_test'
  AND pid <> pg_backend_pid();

GRANT phrasely_restore_test TO postgres;
DROP DATABASE phrasely_restore_test;
REVOKE phrasely_restore_test FROM postgres;
DROP ROLE phrasely_restore_test;
```

`still_elevated` must be false before continuing past that check.

The second temporary membership is required because Cloud SQL's `postgres`
administrator cannot drop a database owned by another role unless it can assume
that owner role. Revoke the membership before dropping the role.

Disable the exact validation secret version after the rehearsal so a stale
credential is not presented as usable. Stop the tunnel, then remove both
temporary network resources:

```sh
gcloud secrets versions list api-cloud-sql-validation-database-url \
  --project="$GCP_PROJECT_ID" \
  --format='table(name,state,createTime)'

export VALIDATION_SECRET_VERSION='<REVIEWED_NUMERIC_VERSION>'

gcloud secrets versions disable "$VALIDATION_SECRET_VERSION" \
  --project="$GCP_PROJECT_ID" \
  --secret=api-cloud-sql-validation-database-url

gcloud compute instances delete "$RESTORE_VM" \
  --project="$GCP_PROJECT_ID" \
  --zone="$GCP_ZONE"

gcloud compute firewall-rules delete "$RESTORE_FIREWALL" \
  --project="$GCP_PROJECT_ID"
```

Confirm the VM and firewall rule are absent. The dump never enters the bastion;
retain or remove the local dump under the approved backup policy.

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

## Rehearsal record: 16 November 2026

The first restore rehearsal completed successfully without a production
cutover:

- source: Railway PostgreSQL 18 custom-format dump
- target: isolated Cloud SQL `phrasely_restore_test` database
- target server: PostgreSQL 18.6
- extensions: `pgcrypto` 1.4, `pg_trgm` 1.6, `vector` 0.8.5
- latest applied Goose migration: 11
- restored counts: 12 users, 524 phrases, 6 OAuth clients
- `idx_phrases_embedding` and the other phrase indexes were present
- an application-role phrase read and pgvector distance query succeeded
- `cloudsqlsuperuser` was revoked before the post-restore application-role check
- the rehearsal database and role were dropped
- the validation secret version was disabled
- the temporary bastion and IAP firewall rule were deleted
- `api-database-url` was not changed; Railway remained the writable production
  database throughout

No database credentials, dump contents, or user phrase content are recorded in
this repository.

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
