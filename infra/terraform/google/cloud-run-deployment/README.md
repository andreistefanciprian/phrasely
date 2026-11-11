# Cloud Run deployment identity

Creates the shared, keyless GitHub Actions identity used to deploy Cloud Run
services. Apply this root before any individual Cloud Run service root.

## Configure and apply

From `infra/terraform/google`:

```sh
cp cloud-run-deployment/backend.hcl.example cloud-run-deployment/backend.hcl
cp cloud-run-deployment/terraform.tfvars.example cloud-run-deployment/terraform.tfvars
```

Set the state bucket, project, region, Artifact Registry repository, and
immutable GitHub repository ID.

From `infra/terraform`:

```sh
make init  TF_TARGET=google/cloud-run-deployment
make check TF_TARGET=google/cloud-run-deployment
make plan  TF_TARGET=google/cloud-run-deployment
make apply TF_TARGET=google/cloud-run-deployment
make output TF_TARGET=google/cloud-run-deployment
```

Pass the `deployer_service_account` output to each Cloud Run service root and
the `GCP_CLOUD_RUN_DEPLOYER_SERVICE_ACCOUNT` GitHub repository variable.
