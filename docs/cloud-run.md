# Frontend on Cloud Run

This guide explains how the frontend Cloud Run service is provisioned, released,
and verified.

## Current scope

Cloud Run currently hosts a validation deployment of the frontend. Railway still
receives production traffic.

Only the frontend runs in Cloud Run. Its `API_HOST` defaults to
`http://127.0.0.1:8080` intentionally, pending cross-cloud backend connectivity.
The health endpoint and public frontend can be tested, but API-backed features
will not work there until `API_HOST` points to a reachable backend.

## Who owns what

| Concern | Owner |
| --- | --- |
| Service configuration, scaling, environment, IAM, and runtime identity | Terraform |
| Frontend image build and push | GitHub Actions |
| Image deployed to the existing service | GitHub Actions |
| Revisions, instances, and traffic execution | Cloud Run |

Terraform lives in:

- `infra/terraform/google/cloud-run-deployment` — shared keyless GitHub deployer identity
- `infra/terraform/google/cloud-run-frontend` — frontend service and runtime identity

The frontend resource ignores later image changes because GitHub Actions owns
the deployed application version. Keep the remaining Cloud Run configuration in
Terraform. The YAML shown by Google Cloud is the generated Knative
representation, not another source of truth.

## Normal release flow

1. Merge a frontend change with a Conventional Commit such as `fix(frontend): ...`.
2. Release Please opens or updates the frontend release PR.
3. Merge the release PR.
4. Release Please creates a tag such as `frontend-v0.18.6`.
5. `publish-frontend-artifact-registry.yml` builds that tag and pushes versioned
   and `latest` images to Artifact Registry.
6. `deploy-frontend-cloud-run.yml` updates the existing Cloud Run service to the
   versioned image.
7. The deployment job requests `/health` and verifies that
   `X-Phrasely-Version` matches the requested version. A failed response,
   missing header, or version mismatch fails the job.

The publish and deploy workflows normally run as reusable jobs inside the
**Release Please** workflow run. GitHub therefore shows
`deploy_frontend_cloud_run / deploy` in the parent run. The standalone deploy
workflow page shows only runs started directly with **Run workflow**.

## GitHub repository variables

The workflows require:

```text
GCP_PROJECT_ID
GCP_REGION
GCP_WORKLOAD_IDENTITY_PROVIDER
GCP_CLOUD_RUN_DEPLOYER_SERVICE_ACCOUNT
GCP_FRONTEND_CLOUD_RUN_SERVICE
GAR_REGISTRY
GAR_REPOSITORY
```

List their configured values with:

```sh
gh variable list
```

`GCP_CLOUD_RUN_DEPLOYER_SERVICE_ACCOUNT` must be the
`deployer_service_account` output from the `cloud-run-deployment` Terraform root.

## Provision or change the service

Apply the deployment identity before the frontend service. From
`infra/terraform`:

```sh
make init  TF_TARGET=google/cloud-run-deployment
make check TF_TARGET=google/cloud-run-deployment
make plan  TF_TARGET=google/cloud-run-deployment
make apply TF_TARGET=google/cloud-run-deployment

make init  TF_TARGET=google/cloud-run-frontend
make check TF_TARGET=google/cloud-run-frontend
make plan  TF_TARGET=google/cloud-run-frontend
make apply TF_TARGET=google/cloud-run-frontend
```

Review every plan before applying it. Use a versioned image tag for
`initial_image`; `latest` is rejected.

## Manual rebuild or redeploy

Normal releases should use the release flow above. The workflows also support
manual recovery:

- **Publish frontend image to Artifact Registry** takes a release tag or commit
  SHA plus the image version.
- **Deploy frontend to Cloud Run** takes an image version that already exists in
  Artifact Registry.

Publishing and deploying are separate actions. A successful image build does not
deploy anything when the publish workflow is started manually.

## Verify a deployment

First check the Release Please run. The frontend publish and deploy jobs must
both be green. Then inspect the live service:

```sh
SERVICE_URL="$(gcloud run services describe frontend \
  --project="$GCP_PROJECT_ID" \
  --region="australia-southeast1" \
  --format='value(status.url)')"

curl --fail --show-error --silent --dump-header - \
  --output /dev/null "$SERVICE_URL/health"
```

The response should be HTTP 200 and include the released version in
`X-Phrasely-Version`.

For configuration or rollout failures, inspect:

```sh
gcloud run services describe frontend \
  --project="$GCP_PROJECT_ID" \
  --region="australia-southeast1"

gcloud run revisions list \
  --service=frontend \
  --project="$GCP_PROJECT_ID" \
  --region="australia-southeast1"
```

Check the GitHub job before changing infrastructure: authentication and image
lookup failures happen before Cloud Run can create a healthy revision.
