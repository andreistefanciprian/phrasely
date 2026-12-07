# Secret Manager containers

Creates the Secret Manager API and connector secret containers used by Phrasely. This root
does not create secret versions or accept secret values, so sensitive values do
not enter Terraform configuration or state.

## Configure and apply

From `infra/terraform/google`:

```sh
cp secrets/backend.hcl.example secrets/backend.hcl
cp secrets/terraform.tfvars.example secrets/terraform.tfvars
```

Set the state bucket and project, then run from `infra/terraform`:

```sh
make init  TF_TARGET=google/secrets
make check TF_TARGET=google/secrets
make plan  TF_TARGET=google/secrets
make apply TF_TARGET=google/secrets
make output TF_TARGET=google/secrets
```

Apply this root before `google/cloud-run-api`.

It also creates the `cloudflare-tunnel-token` container. The
`google/cloudflared-connector` root owns its value through the provider's
write-only `secret_data_wo` field, so the credential is absent from Terraform
plans and state.

`api-cloud-sql-validation-database-url` is deliberately separate from
`api-database-url`. Restore rehearsals use the validation secret while the
production API continues to resolve Cloud SQL from pinned `api-database-url`
version `3`; adding a validation value therefore cannot redirect a Cloud Run
revision.

## Add or rotate values

Add the first version of each required secret outside Terraform:

```sh
printf '%s' "$DATABASE_URL" | \
  gcloud secrets versions add api-database-url --data-file=-

openssl rand -base64 48 | \
  gcloud secrets versions add api-jwt-secret --data-file=-
```

The JWT command generates a new high-entropy secret and uploads it without
printing it or storing it in shell history.

Use the same command to rotate a value. Most secret references consume the
`latest` enabled version when a new Cloud Run revision or Job execution starts.
`DATABASE_URL` is different: the API pins an explicit numeric
`database_url_secret_version`, while Phrase Digest resolves `latest` when it
executes. Follow [`docs/cloud-sql-recovery.md`](../../../../docs/cloud-sql-recovery.md)
for the write freeze, API pin change, and paused-Job rotation procedure. Add
versions only for integrations that are configured.

Avoid passing values directly on the command line because they can be retained
in shell history. Terraform intentionally manages only the containers.
