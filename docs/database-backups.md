# Database backups

`scripts/db-backup.sh` checks connectivity to a PostgreSQL database and creates
backups of it. PostgreSQL client tools run in a disposable `postgres:18` container,
so you only need Docker running locally. Run all commands from the repository root.

## Setup

```sh
cp .env.backup.example .env.backup
chmod 600 .env.backup
```

Edit `.env.backup`:

```sh
DATABASE_URL='postgresql://phrasely:phrasely@localhost:5432/phrasely?sslmode=disable'
BACKUP_DIR='./backups'   # optional, default ./backups
PGCONNECT_TIMEOUT=10     # optional, seconds
```

- The example points at the local Compose database (`docker compose up -d db`).
  `localhost` is mapped to `host.docker.internal` inside the container automatically.
- Production Cloud SQL has private IP only. Reach it through the approved IAP
  bastion tunnel described in [`cloud-sql-recovery.md`](cloud-sql-recovery.md)
  and point the backup configuration at the local forwarded port with the
  required SSL parameters.
- Put the password in the URL (`user:password@host`), URL-encoded, never as a
  `?password=` query parameter. The script rejects that form.
- The file is sourced as Bash: quote values and only use a file you trust.

`.env.backup`, `.env.backup.*` (except the example), `backups/` and `*.dump` are
ignored by Git. Keep one config file per database, for example
`.env.backup.production`.

## Usage

```sh
ENV_FILE=.env.backup ./scripts/db-backup.sh check    # runs SELECT 1, writes nothing
ENV_FILE=.env.backup ./scripts/db-backup.sh backup   # writes a .dump archive
```

`backup` writes a compressed custom-format archive (schema and data) such as
`backups/phrasely-2026-09-08_143000Z-aB12Cd.dump`, with owner-only permissions.
Interrupted dumps are cleaned up. Backups are not encrypted, old ones are not
pruned, and cluster-wide roles are not included.

## Inspect and restore

List an archive's contents:

```sh
docker run --rm -i postgres:18 pg_restore --list < backups/<file>.dump
```

Test a restore into a separate, empty PostgreSQL 18 database that has pgvector
available (never restore straight into production):

```sh
docker run --rm -it --log-driver=none \
  --mount "type=bind,source=$PWD/backups/<file>.dump,target=/backup.dump,readonly" \
  postgres:18 pg_restore --password --exit-on-error --no-owner --no-privileges \
  --host=host.docker.internal --port=5432 --username=phrasely \
  --dbname=phrasely_recovery /backup.dump
```

Enter the password at the prompt. On Linux, add
`--add-host=host.docker.internal:host-gateway` to `docker run`.

## How credentials are protected

- The connection URL reaches the container over stdin, so it never appears in
  Docker arguments, `docker inspect`, or shell history (only the `ENV_FILE` path does).
- Inside the container the password is stripped from the URL and passed to
  `psql`/`pg_dump` via `PGPASSWORD`, keeping it out of process arguments.
- Container logging and core dumps are disabled, the filesystem is read-only, and
  the container is removed on exit.
- PostgreSQL error output is suppressed because it can include connection details.

The password still lives in your config file and in memory while connected.
Keep the config file `chmod 600` and out of Git, and treat `.dump` files as
private data.
