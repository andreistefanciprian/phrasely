# Frontend on Cloud Run

Creates the private-ingress `frontend` Cloud Run service. Public traffic reaches
it only through the internal load balancer and Cloudflare Tunnel. Its default
`run.app` URI is disabled. The frontend reaches the authoritative Cloud
SQL-backed API through the private host route.

Apply [`cloud-run-deployment`](../cloud-run-deployment/README.md) first. GitHub
Actions manages the deployed image; Terraform manages the service configuration.
The service configuration sets `LOG_LEVEL=DEBUG` for request-level diagnostics.

## Configure and apply

From `infra/terraform/google`:

```sh
cp cloud-run-frontend/backend.hcl.example cloud-run-frontend/backend.hcl
cp cloud-run-frontend/terraform.tfvars.example cloud-run-frontend/terraform.tfvars
```

Set the state bucket, project, versioned initial image, the
`deployer_service_account` output from `cloud-run-deployment`, and the remote
state bucket and prefixes. This root reads the network, subnet, API service
name, and token audience directly from the upstream API and private-networking
states. It composes the VPC-only API hostname locally and grants its
runtime identity `roles/run.invoker` on that API.

In Cloud Run, the frontend obtains Google-signed ID tokens from the metadata
server, caches them until shortly before expiry, and sends them in
`X-Serverless-Authorization`. Local development does not set
`API_IDENTITY_AUDIENCE` and does not require Google credentials.

The frontend sets `REVIEWER_LOGIN_ENABLED=true` when the API root's
`reviewer_login_enabled` output is true. Apply the API root first when
enabling or removing reviewer access. See the
[Cloud Run reviewer runbook](../../../../docs/cloud-run.md#configure-reviewer-sign-in).

## Required image gate

Do not apply this root until a frontend image containing workload-token
injection has been released, deployed with the previous API configuration, and
verified through `/health` and `X-Phrasely-Version`. Applying this root with an
older image switches `API_HOST` to the IAM-protected private API without adding
`X-Serverless-Authorization`, causing every API request to fail with Cloud Run
403 responses.

From `infra/terraform`:

```sh
make init  TF_TARGET=google/cloud-run-frontend
make check TF_TARGET=google/cloud-run-frontend
make plan  TF_TARGET=google/cloud-run-frontend
make apply TF_TARGET=google/cloud-run-frontend
make output TF_TARGET=google/cloud-run-frontend
```

## Configure GitHub Actions

After applying both Terraform roots, configure the deployment workflow's
repository variables:

```sh
gh variable set GCP_REGION --body "australia-southeast1"
gh variable set GCP_FRONTEND_CLOUD_RUN_SERVICE --body "frontend"
gh variable set GCP_CLOUD_RUN_DEPLOYER_SERVICE_ACCOUNT \
  --body "CLOUD_RUN_DEPLOYMENT_OUTPUT"
```

The existing `GCP_PROJECT_ID`, `GCP_WORKLOAD_IDENTITY_PROVIDER`, `GAR_REGISTRY`,
and `GAR_REPOSITORY` variables are reused.
