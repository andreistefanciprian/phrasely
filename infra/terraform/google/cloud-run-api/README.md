# Private API on Cloud Run

Creates the private `api` Cloud Run service. The service accepts only internal
Cloud Run ingress and keeps IAM invocation checks enabled. It does not grant
`roles/run.invoker` to `allUsers` or any other principal.

Apply [`cloud-run-deployment`](../cloud-run-deployment/README.md) and
[`secrets`](../secrets/README.md) first. GitHub Actions manages the deployed
image; Terraform manages service configuration, runtime identity, and secret
access.

## Populate secrets

The `google/secrets` root creates the containers. Add an enabled version for the
required secrets before applying this root:

```sh
printf '%s' "$DATABASE_URL" | gcloud secrets versions add api-database-url --data-file=-
printf '%s' "$JWT_SECRET" | gcloud secrets versions add api-jwt-secret --data-file=-
```

This root only grants its runtime identity access to the named containers, so
secret values never enter Terraform state.

## Configure and apply

From `infra/terraform/google`:

```sh
cp cloud-run-api/backend.hcl.example cloud-run-api/backend.hcl
cp cloud-run-api/terraform.tfvars.example cloud-run-api/terraform.tfvars
```

Set the state bucket, project, versioned initial image, existing secret IDs, and
the `deployer_service_account` output from `cloud-run-deployment`.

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
`X-Serverless-Authorization`, leaving the user's Phrasely JWT in
`Authorization`. Set the token audience to this root's `service_url` output.
Requests themselves use the private hostname created by
[`private-service-routing`](../private-service-routing/README.md).
