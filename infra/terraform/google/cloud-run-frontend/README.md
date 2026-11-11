# Frontend on Cloud Run

Creates the public `frontend` Cloud Run service. Railway continues to receive
production traffic and remains unchanged.

Apply [`cloud-run-deployment`](../cloud-run-deployment/README.md) first. GitHub
Actions manages the deployed image; Terraform manages the service configuration.

## Configure and apply

From `infra/terraform/google`:

```sh
cp cloud-run-frontend/backend.hcl.example cloud-run-frontend/backend.hcl
cp cloud-run-frontend/terraform.tfvars.example cloud-run-frontend/terraform.tfvars
```

Set the state bucket, project, versioned initial image, and the
`deployer_service_account` output from `cloud-run-deployment`.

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
