# Private API on Cloud Run

Creates the private `api` Cloud Run service. The service accepts only internal
Cloud Run ingress and keeps IAM invocation checks enabled. It does not grant
`roles/run.invoker` to `allUsers` or any other principal. Its default
`run.app` URI is disabled; callers use the private load-balancer hostname.
The original Cloud Run HTTPS origin remains the stable workload identity
audience even though requests can no longer resolve through that route.

Apply [`cloud-run-deployment`](../cloud-run-deployment/README.md) and
[`secrets`](../secrets/README.md) first. Apply
[`private-networking`](../private-networking/README.md) before this root. GitHub
Actions manages the deployed image; Terraform manages service configuration,
runtime identity, network attachment, and secret access.

Terraform sets `LOG_LEVEL=DEBUG` by default for request-level diagnostics. Set
`log_level` to another validated level in environment-specific tfvars when less
verbose Cloud Logging is required.

The API uses Direct VPC egress with `PRIVATE_RANGES_ONLY` on the shared
application network and subnet. This is required to reach the private-IP-only
Cloud SQL instance while public services such as Resend and ElevenLabs continue
to use normal internet egress. The network and subnet names come from the
private-networking remote state rather than duplicated input values.

## Populate secrets

The `google/secrets` root creates the containers. Add an enabled version for the
required secrets before applying this root:

```sh
printf '%s' "$DATABASE_URL" | gcloud secrets versions add api-database-url --data-file=-
printf '%s' "$JWT_SECRET" | gcloud secrets versions add api-jwt-secret --data-file=-
```

This root only grants its runtime identity access to the named containers, so
secret values never enter Terraform state. Set
`database_url_secret_version` to the reviewed enabled numeric version that the
API must consume. `latest` is rejected: adding a secret version is inert until
a reviewed API plan changes this pin and creates a new revision.

Production pins `api-database-url` version `3`, which selects the private-IP
Cloud SQL PostgreSQL 18 database. The ignored production tfvars are the source
of this environment-specific version; do not commit the database URL.

Phrase-audio synthesis and caching require the existing
`api-elevenlabs-api-key`, `api-r2-access-key-id`, and
`api-r2-secret-access-key` containers in `secret_environment_variables`, in
addition to the plain ElevenLabs model/voice and R2 endpoint/bucket settings.
The API runtime identity receives access only to the containers named in that
map. Keep values out of tfvars and add or rotate their versions through stdin.

## Configure and apply

The optional `reviewer_login` object takes the dedicated account's `user_id`
and `password_hash_secret_version`, both strings. The latter pins an enabled
numeric version of `api-reviewer-password-hash`. A null value omits the
reviewer settings and the associated secret grant. See the
[Cloud Run reviewer runbook](../../../../docs/cloud-run.md#configure-reviewer-sign-in)
for provisioning and rollback order.

From `infra/terraform/google`:

```sh
cp cloud-run-api/backend.hcl.example cloud-run-api/backend.hcl
cp cloud-run-api/terraform.tfvars.example cloud-run-api/terraform.tfvars
```

Set the state bucket, project, versioned initial image, existing secret IDs,
explicit database secret version, stable `service_identity_audience`, and the
`deployer_service_account` output from `cloud-run-deployment`. Set the audience
to the service's existing Cloud Run HTTPS origin before disabling its default
URI; do not derive it from the post-lockdown `uri` attribute, which becomes
empty. Set the Terraform state bucket and keep the private-networking prefix on
the existing root boundary.

For a database credential change or rollback, first add the secret value
through stdin, record only its numeric version, then change only
`database_url_secret_version`. The saved plan must show the API template
changing from one numeric version to the other and must not expose either
value. Apply only while writes are frozen, then require the new revision to be
ready before reopening ingress.

From `infra/terraform`:

```sh
make init  TF_TARGET=google/cloud-run-api
make check TF_TARGET=google/cloud-run-api
make plan  TF_TARGET=google/cloud-run-api
make apply TF_TARGET=google/cloud-run-api
make output TF_TARGET=google/cloud-run-api
```

## Configure GitHub Actions

After applying the Terraform root, configure the API service name:

```sh
gh variable set GCP_API_CLOUD_RUN_SERVICE --body "api"
```

The existing Google Cloud, Workload Identity, deployer service account, and
Artifact Registry variables are reused.

## Connectivity

The generated service URL is not publicly reachable. Callers must both originate
from an ingress source accepted by Cloud Run and hold `roles/run.invoker`.
The frontend Terraform root grants that role to its own runtime identity after
reading this root's service name from remote state.

The frontend sends a Google-signed ID token in
`X-Serverless-Authorization`, leaving the user's Living Vocabulary JWT in
`Authorization`. Existing consumers use this root's compatibility
`service_url` output; it and the clearer `service_identity_audience` output both
return the explicit stable audience rather than the disabled route URI.
Requests themselves use the private hostname created by
[`private-service-routing`](../private-service-routing/README.md).
