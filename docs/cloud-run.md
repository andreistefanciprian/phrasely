# Cloud Run deployments

This guide explains how the frontend, private API, private MCP service, and
Phrase Digest Cloud Run Job are provisioned, released, and verified.

## Current scope

Cloud Run currently hosts validation deployments of the frontend, private API,
and private MCP service. MCP `0.13.0` is deployed and its release workflow is
green; full path validation remains deferred until PR 5 adds Cloudflare Tunnel.
Railway still receives production traffic. PR 5 Terraform defines the
Cloudflare Tunnel and connector path; follow
[`cloudflare-tunnel.md`](cloudflare-tunnel.md) for provisioning, validation,
and rollback.

The repository can provision a shared VPC and regional internal Application
Load Balancer for private frontend-to-API traffic. The API uses internal-only
ingress and requires IAM authentication. Until the private-networking and
private-service-routing roots and updated service settings are applied, the
frontend's `API_HOST` can remain on its intentionally local default and
API-backed features will not work in the validation deployment.

## Who owns what

| Concern | Owner |
| --- | --- |
| Service configuration, scaling, environment, IAM, and runtime identity | Terraform |
| Frontend image build and push | GitHub Actions |
| Image deployed to the existing service | GitHub Actions |
| Revisions, instances, and traffic execution | Cloud Run |
| API and connector secret containers | Terraform |
| API secret values and versions | Operator / separate secrets configuration |
| Cloudflare connector token version | Terraform write-only input; value absent from plan and state |
| API runtime access to named secrets | Terraform |
| MCP service, runtime identity, private API access, and scaling | Terraform |
| Phrase Digest Job, runtime identity, exact secret access, and paused schedule | Terraform |
| VPC, subnets, private DNS zone, and Private Service Access | Terraform |
| Internal load balancer, serverless NEGs, host routes, and service DNS records | Terraform |
| Cloudflare Tunnel, frontend/MCP public routes, and public DNS records | Terraform |
| Private connector VM, identity, Secret Manager access, and Cloud NAT | Terraform |
| Cloud SQL instance, database, backups, and deletion protection | Terraform |
| Database users, passwords, and Secret Manager versions | Operator |

Terraform lives in:

- `infra/terraform/google/cloud-run-deployment` — shared keyless GitHub deployer identity
- `infra/terraform/google/secrets` — Secret Manager containers without secret values or versions
- `infra/terraform/google/cloud-run-frontend` — frontend service and runtime identity
- `infra/terraform/google/cloud-run-api` — private API service, runtime identity, and secret access
- `infra/terraform/google/cloud-run-mcp` — private MCP service, runtime identity, and API invocation access
- `infra/terraform/google/cloud-run-phrase-digest` — one-shot worker Job, dedicated identities, and paused Scheduler trigger
- `infra/terraform/google/private-networking` — shared VPC, subnets, private DNS zone, and Private Service Access
- `infra/terraform/google/private-service-routing` — regional internal load balancer, API serverless NEG, host routing, and API DNS record
- `infra/terraform/google/cloudflared-connector` — private connector VM, write-only tunnel-token version, and outbound NAT
- `infra/terraform/google/cloud-sql` — private PostgreSQL 18 instance, database, backups, and recovery settings
- `infra/terraform/cloudflare/tunnel` — remotely managed tunnel and frontend/MCP ingress configuration
- `infra/terraform/cloudflare/public-routing` — final production DNS cutover from Railway to the tunnel

The service resources ignore later image changes because GitHub Actions owns
the deployed application versions. Keep the remaining Cloud Run configuration
in Terraform. The YAML shown by Google Cloud is the generated Knative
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
7. Because frontend ingress is private, the deployment job requires the newest
   revision to be ready and verifies the requested versioned image through the
   Cloud Run control plane. Verify `/health` and `X-Phrasely-Version` through
   the Cloudflare hostname after the tunnel is active.

Backend releases follow the same publish-then-deploy sequence. Because the API
has internal-only ingress, a GitHub-hosted runner cannot call `/health`. Cloud
Run executes the API startup probe internally; the workflow then uses the Cloud
Run control plane to require the newest revision to be ready and confirm that it
uses the requested versioned image.

MCP releases use the same control-plane verification as the API because MCP
also has internal-only ingress.

Phrase Digest uses the backend release version. The backend release publishes
the one-shot worker image, then updates the existing Cloud Run Job to that
versioned image. Deployment verifies the Job configuration through the control
plane but never executes it; an execution can send real email.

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
GCP_API_CLOUD_RUN_SERVICE
GCP_MCP_CLOUD_RUN_SERVICE
GCP_PHRASE_DIGEST_CLOUD_RUN_JOB
GAR_REGISTRY
GAR_REPOSITORY
```

Configure every variable before running a publish or deployment workflow.
Replace the three Terraform output placeholders with values from the named
roots:

```sh
gh variable set GCP_PROJECT_ID --body "YOUR_GCP_PROJECT_ID"
gh variable set GCP_REGION --body "australia-southeast1"
gh variable set GCP_WORKLOAD_IDENTITY_PROVIDER \
  --body "ARTIFACT_REGISTRY_WORKLOAD_IDENTITY_PROVIDER_OUTPUT"
gh variable set GCP_CLOUD_RUN_DEPLOYER_SERVICE_ACCOUNT \
  --body "CLOUD_RUN_DEPLOYMENT_DEPLOYER_SERVICE_ACCOUNT_OUTPUT"

gh variable set GCP_FRONTEND_CLOUD_RUN_SERVICE --body "frontend"
gh variable set GCP_API_CLOUD_RUN_SERVICE --body "api"
gh variable set GCP_MCP_CLOUD_RUN_SERVICE --body "mcp"
gh variable set GCP_PHRASE_DIGEST_CLOUD_RUN_JOB --body "phrase-digest"

gh variable set GAR_REGISTRY \
  --body "ARTIFACT_REGISTRY_DOCKER_REGISTRY_OUTPUT"
gh variable set GAR_REPOSITORY --body "phrasely"
```

`GCP_WORKLOAD_IDENTITY_PROVIDER` and `GAR_REGISTRY` come from the
`workload_identity_provider` and `docker_registry` outputs of the
`artifact-registry` root. `GCP_CLOUD_RUN_DEPLOYER_SERVICE_ACCOUNT` comes from
the `deployer_service_account` output of the `cloud-run-deployment` root. The
three service-name values and Phrase Digest job name must match their
corresponding Terraform values.

Service-name variables only tell deployment workflows which existing service
to update; they do not provision services. Apply each Cloud Run Terraform root
before running its deployment workflow. In particular, apply `cloud-run-mcp`
before the first MCP deployment so Terraform creates the dedicated `mcp-run`
runtime identity and its scoped impersonation grant.
Apply `cloud-run-phrase-digest` before its first deployment workflow so the
dedicated runtime identity and Job already exist.

List and verify the configured values with:

```sh
gh variable list
```

## Provision or change the service

Apply the deployment identity, secret containers, and network foundation before
the services. The API, MCP, and frontend services must exist before their
serverless NEGs and routing can be created. Publish a versioned MCP image containing
workload-token injection before applying the MCP root. From `infra/terraform`:

```sh
make init  TF_TARGET=google/cloud-run-deployment
make check TF_TARGET=google/cloud-run-deployment
make plan  TF_TARGET=google/cloud-run-deployment
make apply TF_TARGET=google/cloud-run-deployment

make init  TF_TARGET=google/secrets
make check TF_TARGET=google/secrets
make plan  TF_TARGET=google/secrets
make apply TF_TARGET=google/secrets

make init  TF_TARGET=google/private-networking
make check TF_TARGET=google/private-networking
make plan  TF_TARGET=google/private-networking
make apply TF_TARGET=google/private-networking

make init  TF_TARGET=google/cloud-sql
make check TF_TARGET=google/cloud-sql
make plan  TF_TARGET=google/cloud-sql
# Apply only after reviewing both the plan and estimated monthly cost.
make apply TF_TARGET=google/cloud-sql

# Add the required first secret versions after the containers exist.
printf '%s' "$DATABASE_URL" | \
  gcloud secrets versions add api-database-url --data-file=-
openssl rand -base64 48 | \
  gcloud secrets versions add api-jwt-secret --data-file=-

make init  TF_TARGET=google/cloud-run-api
make check TF_TARGET=google/cloud-run-api
make plan  TF_TARGET=google/cloud-run-api
make apply TF_TARGET=google/cloud-run-api

make init  TF_TARGET=google/cloud-run-mcp
make check TF_TARGET=google/cloud-run-mcp
make plan  TF_TARGET=google/cloud-run-mcp
make apply TF_TARGET=google/cloud-run-mcp

make init  TF_TARGET=google/cloud-run-phrase-digest
make check TF_TARGET=google/cloud-run-phrase-digest
make plan  TF_TARGET=google/cloud-run-phrase-digest
# Confirm the Scheduler is paused and secret IAM is limited to the two named secrets.
make apply TF_TARGET=google/cloud-run-phrase-digest

```

Before the first frontend root apply, merge and release the frontend code
that sends `X-Serverless-Authorization`, then let the normal release workflow
deploy that versioned image while the service still has its previous API
configuration. Confirm `/health` returns the released `X-Phrasely-Version`.

Only after that compatible image is healthy, plan and apply the frontend
networking and API configuration:

```sh

make init  TF_TARGET=google/cloud-run-frontend
make check TF_TARGET=google/cloud-run-frontend
make plan  TF_TARGET=google/cloud-run-frontend
make apply TF_TARGET=google/cloud-run-frontend

make init  TF_TARGET=google/private-service-routing
make check TF_TARGET=google/private-service-routing
make plan  TF_TARGET=google/private-service-routing
make apply TF_TARGET=google/private-service-routing
```

The apply order is network foundation, API, MCP, the compatible frontend image
and frontend root, then private service routing. The routing root reads the
network and all three Cloud Run services from remote state. The frontend reads
network and API outputs, composes the private API origin from its VPC-only
hostname, and creates its scoped API invoker grant. This direction avoids a
Terraform-state dependency cycle when routing creates the frontend NEG.

The Cloud SQL root can be applied any time after the network foundation. It
creates a private PostgreSQL 18 Enterprise instance but does not change the
API's `DATABASE_URL`. Keep production on Railway while following
[`cloud-sql-migration.md`](cloud-sql-migration.md) for the restore rehearsal.
Do not add the Cloud SQL URL as the latest `api-database-url` version until the
final write freeze and cutover are explicitly approved.

The Phrase Digest root reads the existing application VPC and subnet from
remote state. It uses `PRIVATE_RANGES_ONLY` Direct VPC egress so the same Job
can reach private-IP Cloud SQL after cutover without routing public Resend
traffic through the VPC. The Job deliberately reuses `api-database-url` and
`api-resend-api-key`, but its dedicated runtime identity can access only those
two secret containers. Confirm the live Railway cron expression before apply;
the Scheduler is created paused regardless and PR 6 owns enabling it.

The frontend uses Direct VPC egress for private ranges and calls
`http://api.internal.getphrasely.com`. It sends a Google-signed ID token in
`X-Serverless-Authorization`; the existing Phrasely JWT remains in
`Authorization`. Cloudflare remains authoritative for public
`getphrasely.com` DNS. Google Cloud DNS serves only the VPC-visible
`internal.getphrasely.com` private zone.

The internal load-balancer frontend intentionally uses HTTP. This private hop
relies on Google Cloud's network-layer authentication, integrity protection,
and encryption, while Cloud Run IAM authenticates API callers. See the
[`private-service-routing` decision](../infra/terraform/google/private-service-routing/README.md#http-frontend-decision)
for the HTTPS tradeoff and revisit triggers.

Review every plan before applying it. Use a versioned image tag for
`initial_image`; `latest` is rejected. The API requires enabled
`api-database-url` and `api-jwt-secret` versions before its first apply. See the
[`google/secrets` runbook](../infra/terraform/google/secrets/README.md) for
optional integration secrets and rotation.

The routing apply adds frontend, MCP, and API serverless NEGs only after all
three services exist. The Cloudflare root creates public routes for frontend
and MCP only; it never publishes the private API hostname. Follow the tunnel
runbook for connector-token bootstrap and staged DNS cutover.

## Manual rebuild or redeploy

Normal releases should use the release flow above. The workflows also support
manual recovery:

- **Publish frontend image to Artifact Registry** takes a release tag or commit
  SHA plus the image version.
- **Deploy frontend to Cloud Run** takes an image version that already exists in
  Artifact Registry.
- **Deploy API to Cloud Run** takes an API image version that already exists in
  Artifact Registry.
- **Deploy MCP to Cloud Run** takes an MCP image version that already exists in
  Artifact Registry.
- **Deploy Phrase Digest to Cloud Run** takes a backend image version that
  already exists in Artifact Registry.

Publishing and deploying are separate actions. A successful image build does not
deploy anything when the publish workflow is started manually.

Deploying Phrase Digest changes only the Job image. It does not start an
execution.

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

For the private API, verify rollout state through the Cloud Run control plane:

```sh
LATEST_CREATED="$(gcloud run services describe api \
  --project="$GCP_PROJECT_ID" \
  --region="australia-southeast1" \
  --format='value(status.latestCreatedRevisionName)')"
LATEST_READY="$(gcloud run services describe api \
  --project="$GCP_PROJECT_ID" \
  --region="australia-southeast1" \
  --format='value(status.latestReadyRevisionName)')"

test "$LATEST_CREATED" = "$LATEST_READY"

gcloud run revisions describe "$LATEST_READY" \
  --project="$GCP_PROJECT_ID" \
  --region="australia-southeast1" \
  --format='yaml(metadata.name,spec.containers[0].image,status.imageDigest,status.conditions)'
```

The created and ready revision names must match. Cloud Run resolves the
requested versioned image to an immutable digest in the revision, and the
conditions show whether Cloud Run's internal startup probe succeeded. A normal
GitHub-hosted runner cannot call the API `/health` endpoint because the service
uses internal-only ingress.

The API and MCP startup probes and matching created/ready revisions are their
`/health` verification. A GitHub-hosted runner cannot call `/health` through
the private load balancer, and this migration does not add a public diagnostic
route solely for that purpose.

For the MCP validation deployment, the successful startup probe, matching
created/ready revision, versioned-image verification, and green release
workflow complete PR 3's deployment checks. Do not create a temporary VPC
client solely to exercise the internal load balancer.

Defer the full MCP path validation until PR 5 adds the real `cloudflared`
connector. Then verify `/health`, both well-known OAuth discovery documents,
registration, authorization, token exchange, refresh, revocation, MCP
initialization, `tools/list`, authenticated collection tools, and the embedded
UI through `mcp.getphrasely.com`. Also confirm Cloudflare does not cache or
challenge MCP and OAuth routes, preserves `Authorization` and
`WWW-Authenticate`, and that MCP-to-API requests preserve the user's OAuth
token while adding the Google workload token.

For Phrase Digest, verify the configured Job without executing it:

```sh
gcloud run jobs describe phrase-digest \
  --project="$GCP_PROJECT_ID" \
  --region="australia-southeast1"

gcloud scheduler jobs describe phrase-digest \
  --project="$GCP_PROJECT_ID" \
  --location="australia-southeast1"
```

Confirm the image has an explicit backend version, the Job uses
`phrase-digest-run`, Direct VPC egress targets the application subnet, and the
Scheduler state is paused. Manual execution can send real email; follow the
[`cloud-run-phrase-digest` runbook](../infra/terraform/google/cloud-run-phrase-digest/README.md#manual-execution)
for execution and delivery verification.

After applying the networking, routing, API, and frontend roots, complete these
private-path checks from the frontend:

1. Submit a valid email on `/login`. Confirm the browser receives the normal
   success page and the API logs `POST /auth/request` without a Cloud Run 403.
2. Sign in and load `/phrases`. Confirm `GET /fd/phrases` returns 200 and the API
   logs the corresponding authenticated `GET /api/v1/phrases` request.
3. On `/shuffle`, play a saved phrase. Confirm the audio response succeeds and
   the API logs `GET /api/v1/phrases/{id}/audio`.
4. Inspect internal load-balancer request logs and confirm these requests use
   the `api.internal.getphrasely.com` host route.

Record these checks as pending until the Terraform plans have been reviewed and
applied. A Cloud Run 403 before the API logs a request usually means the
frontend runtime identity lacks `roles/run.invoker` or the ID-token audience is
wrong. A name-resolution or connection failure instead points to Direct VPC
egress, private DNS, or internal load-balancer routing.

## Roll back private frontend-to-API connectivity

Rollback does not require deleting the VPC or load balancer. Check out the last
known-good frontend Terraform revision, plan that frontend root against the
current state, and restore the previous frontend `API_HOST` value. For the
current validation deployment, that value is `http://127.0.0.1:8080`; record a
different known-good value in the cutover checklist before production traffic
moves.

Before applying, require the frontend plan to show all of these changes:

- restore the previous `API_HOST` value;
- remove `API_IDENTITY_AUDIENCE`;
- remove the frontend revision's Direct VPC `vpc_access` configuration; and
- remove the frontend runtime identity's `roles/run.invoker` membership on the
  API.

The plan must not delete or modify the API, VPC, subnets, private DNS zone,
Private Service Access connection, internal load balancer, or serverless NEG.
Apply only the frontend root after confirming that boundary. The API remains
internal and IAM-protected. Keep the networking and routing resources available
until the rollback decision is final; destroy them only through a separately
reviewed Terraform plan.
