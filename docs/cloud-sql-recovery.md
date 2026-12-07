# Cloud SQL backup and recovery

Cloud SQL PostgreSQL 18 is the authoritative writable production database. The
API reaches its private address through `PRIVATE_RANGES_ONLY` Direct VPC egress
and pins `api-database-url` version `3` in ignored production tfvars. Terraform
manages the instance, database, backups, and deletion protection; operators
manage database roles, passwords, secret versions, backups, and restores.

## Production configuration

- PostgreSQL 18 Enterprise, zonal `db-g1-small`
- private IPv4 only on the application VPC
- 10 GiB SSD with automatic storage growth
- daily backups, 14 retained backups, and seven days of point-in-time recovery
- Terraform and Cloud SQL API deletion protection
- application role owns its database objects so API startup can run Goose
  migrations, but is not a member of `cloudsqlsuperuser`
- `pgcrypto`, `pg_trgm`, and `vector` extensions
- `idx_phrases_embedding` HNSW index for semantic search

The shared-core tier is proportional to the current workload and is not covered
by the Cloud SQL SLA. Increase `tier` after sustained CPU or memory pressure;
the change restarts the instance. Change `availability_type` to `REGIONAL` only
when the additional availability justifies approximately doubling compute cost.

## Credential and secret boundary

Terraform never accepts a database password or connection URL. It deliberately
consumes the reviewed numeric Secret Manager version through ignored production
tfvars so the API revision is pinned without exposing the secret value. Never
place credentials in Terraform, tfvars, plans, state, command arguments, Git,
documentation, or logs.

`api-database-url` contains production connection URLs. The API requires an
explicit numeric `database_url_secret_version`; `latest` is rejected. Adding a
new enabled version is inert until a reviewed API plan changes the pin and
creates a ready revision. Phrase Digest resolves `latest` when an execution
starts, so pause Cloud Scheduler during any database-secret rotation.

Add a value through stdin and clear the shell variable immediately:

```sh
set +x
printf '%s' "$CLOUD_SQL_DATABASE_URL" | \
  gcloud secrets versions add api-database-url \
    --project="$GCP_PROJECT_ID" \
    --data-file=-
unset CLOUD_SQL_DATABASE_URL
```

Record only the returned numeric version. Do not disable an old version until
the new revision and rollback path are verified.

## Private administration path

Cloud SQL has no public address. Administrative access uses a short-lived VM in
the application VPC, an IAP-only SSH firewall rule, and a local port forward to
the current private database address. The VM must have no public IP, service
account, API scopes, or durable data. Restrict SSH to `35.235.240.0/20` and a
dedicated network tag.

Use PostgreSQL 18 client tools through disposable containers. Keep dumps on the
operator machine, mount them read-only into restore containers, disable
container logging, and never copy them to the bastion or a storage bucket.
Remove the VM and firewall rule after the operation and confirm both are absent.

## Create a production backup

Use an ignored, owner-only environment file whose URL points through the active
local IAP port forward:

```sh
ENV_FILE=.env.backup.cloud-sql ./scripts/db-backup.sh check
ENV_FILE=.env.backup.cloud-sql ./scripts/db-backup.sh backup
```

The script uses PostgreSQL 18 `pg_dump` and writes a custom-format archive.
Treat the result as production data. Record its SHA-256 checksum, archive size,
server version, latest applied Goose migration, extension/index inventory, and
non-sensitive aggregate counts. Never record credentials, dump contents,
tokens, magic links, or phrase content.

## Restore rehearsal

Never restore over production to test a backup. Through the private
administration path, create a dedicated temporary login and empty database.
Set the password interactively with `\password`. Temporarily grant
`cloudsqlsuperuser` only so the supported extensions can be restored.

Restore with PostgreSQL 18 tools and these flags:

```text
--exit-on-error --no-owner --no-privileges
```

Immediately revoke `cloudsqlsuperuser`. Verify:

1. PostgreSQL 18 and the expected `pgcrypto`, `pg_trgm`, and `vector` versions.
2. Every Goose migration is applied.
3. Expected tables, sequences, constraints, triggers, and indexes exist,
   including `idx_phrases_embedding`.
4. The rehearsal role owns its database objects and is not a member of
   `cloudsqlsuperuser`.
5. Aggregate counts match the backup source.
6. An application-role read and pgvector distance query succeed.

Connect as the Cloud SQL administrator to the separate `postgres` database
before cleanup. Disable login, terminate rehearsal sessions, drop the temporary
database and role, disable any rehearsal-only secret version, close the tunnel,
and remove the temporary network resources.

## Recovery and rollback

Before a restore or database-secret change, declare a maintenance window,
owner, rollback decision-maker, observation period, known-good API revision and
image, current numeric secret version, and objective rollback triggers.

1. Close public ingress and pause Cloud Scheduler.
2. Wait beyond the longest request timeout and confirm no API or Phrase Digest
   sessions are writing.
3. Capture and verify a final backup of the authoritative database.
4. Restore only into an empty replacement database and repeat every rehearsal
   check.
5. Add the replacement URL through stdin, update only the ignored numeric pin,
   and save a Terraform plan.
6. Require the plan to change the API template from one numeric version to the
   other without exposing either value or changing unrelated resources.
7. Apply the reviewed plan, require the newest revision to be ready with 100%
   traffic, and verify the expected secret reference before reopening ingress.
8. Validate health, magic-link authentication, disposable phrase CRUD,
   semantic search, OAuth, MCP tools and inline UI, and frontend `/fd` behavior.
9. After separate confirmation that real email may be sent, deliberately run
   Phrase Digest once. Verify execution status, logs, accepted delivery, and
   `last_sent_at`, then restore the reviewed Scheduler state.

If the replacement has not accepted writes, roll the API back to the recorded
numeric version under closed ingress. If it has accepted writes, keep both
databases non-writable until the write set is reconciled; never repoint the API
to stale data. Prefer fixing forward or restoring a new verified backup from
the now-authoritative database. Any overwrite, replacement, reconciliation, or
deletion requires separate explicit approval.

Do not delete the current database, backups, dumps, or old secret versions as
part of an application rollback.
