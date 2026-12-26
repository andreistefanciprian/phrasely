# Cloud Run deployments

This guide explains how the frontend, private API, private MCP service, and
Phrase Digest Cloud Run Job are provisioned, released, and verified.

## Current scope

Cloud Run hosts the production frontend, private API, and private MCP service.
Public frontend and MCP traffic reaches their internal-only origins through
Cloudflare Tunnel and the regional internal Application Load Balancer. The API
is available only on the private host route and requires IAM authentication.
Terraform configures the three default `run.app` URIs as disabled. That
lockdown is active in production.

Cloud SQL PostgreSQL 18 is the authoritative writable database. The API reaches
its private address through Direct VPC egress and pins
`api-database-url` version `3`. Cloud Scheduler runs Phrase Digest at
`30 8 * * *` in `Australia/Adelaide` (8:30 AM). See
[`cloud-sql-runbook.md`](cloud-sql-runbook.md) for operator access and logical
backup procedures.

The Cloudflare tunnel Terraform root gives enrolled operator devices a path to
only the Cloud SQL private `/32` through an include-mode WARP profile. This
path does not publish Cloud SQL and does not replace database authentication or
TLS.

The canonical public origins are `https://livingvocabulary.com` for the
frontend, `https://mcp.livingvocabulary.com` for MCP, and
`https://assets.livingvocabulary.com` for editorial audio. Internal `phrasely`
service, state, database, bucket, and header identifiers remain stable
implementation names.

Terraform sets `LOG_LEVEL=DEBUG` on the frontend, API, MCP, and Phrase Digest
Cloud Run workloads. This enables request-level diagnostics across the full
production path and increases Cloud Logging volume. To reduce verbosity, change
the frontend and MCP values in their service roots and set `log_level` for the
API and Phrase Digest roots, then plan and apply only those four roots.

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
| Phrase Digest Job, runtime identity, exact secret access, and Scheduler state | Terraform |
| VPC, subnets, private DNS zone, and Private Service Access | Terraform |
| Internal load balancer, serverless NEGs, host routes, and service DNS records | Terraform |
| Cloudflare Tunnel, frontend/MCP public routes, Cloud SQL `/32` WARP route, default device profile, and public DNS records | Terraform |
| Private connector VM, identity, Secret Manager access, and Cloud NAT | Terraform |
| Cloud SQL instance, database, backups, and deletion protection | Terraform |
| Database users, passwords, and Secret Manager versions | Operator |

Terraform lives in:

- `infra/terraform/google/cloud-run-deployment` — shared keyless GitHub deployer identity
- `infra/terraform/google/secrets` — Secret Manager containers without secret values or versions
- `infra/terraform/google/cloud-run-frontend` — frontend service and runtime identity
- `infra/terraform/google/cloud-run-api` — private API service, runtime identity, and secret access
- `infra/terraform/google/cloud-run-mcp` — private MCP service, runtime identity, and API invocation access
- `infra/terraform/google/cloud-run-phrase-digest` — one-shot worker Job, dedicated identities, and Scheduler trigger
- `infra/terraform/google/private-networking` — shared VPC, subnets, private DNS zone, and Private Service Access
- `infra/terraform/google/private-service-routing` — regional internal load balancer, API serverless NEG, host routing, and API DNS record
- `infra/terraform/google/cloudflared-connector` — private connector VM, write-only tunnel-token version, and outbound NAT
- `infra/terraform/google/cloud-sql` — private PostgreSQL 18 instance, database, backups, and recovery settings
- `infra/terraform/cloudflare/tunnel` — remotely managed tunnel, frontend/MCP ingress configuration, and least-privilege WARP route to Cloud SQL
- `infra/terraform/cloudflare/public-routing` — production frontend, MCP, and WWW DNS routing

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

## First-time provisioning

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

# Add the required first secret versions after the containers exist. Record the
# numeric DATABASE_URL version and pin it in cloud-run-api/terraform.tfvars.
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
# Keep scheduler_paused=true until a deliberate manual execution succeeds.
# Confirm secret IAM is limited to the two named secrets.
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

## Change an existing service

For routine changes, run `make check`, `make plan`, and `make apply` only for
the affected Terraform root. Do not add secret versions as part of an ordinary
service change. Database-secret rotation is intentionally not a manual runbook;
design and automate the coordinated database, API, and Phrase Digest cutover
before rotating it. JWT and integration-secret rotation follows the
[`google/secrets` runbook](../infra/terraform/google/secrets/README.md).

Changing log verbosity is a configuration rollout: plan each affected Cloud
Run root and confirm that only `LOG_LEVEL` and the resulting revision templates
change. Apply order is not significant because the workloads do not depend on
one another's log level. Roll back by restoring the prior level and applying
the same roots; no image, IAM, ingress, secret, or network change is required.

Review the planned Phrase Digest Scheduler state rather than forcing it paused:
new environments keep the safe `scheduler_paused = true` default until their
first deliberate execution succeeds, while production uses
`scheduler_paused = false`.

When a reviewed change spans the full stack, its apply order is network
foundation, API, MCP, the compatible frontend image and frontend root, then
private service routing. The routing root reads the
network and all three Cloud Run services from remote state. The frontend reads
network and API outputs, composes the private API origin from its VPC-only
hostname, and creates its scoped API invoker grant. This direction avoids a
Terraform-state dependency cycle when routing creates the frontend NEG.

The API root reads the shared application network and subnet from the
private-networking remote state and attaches the service with Direct VPC egress
set to `PRIVATE_RANGES_ONLY`. This path is required for the API to reach
private-IP Cloud SQL without sending public integration traffic through the
VPC.

The Cloud SQL root creates the authoritative private PostgreSQL 18 Enterprise
instance but does not manage database credentials or change the API's
`DATABASE_URL`. The API pins `api-database-url` to explicit numeric version `3`
through `database_url_secret_version`; `latest` is not accepted. Future
database-secret changes require a reviewed API plan, a ready revision, and a
separately reviewed automated rotation procedure.

The Phrase Digest root reads the existing application VPC and subnet from
remote state. It uses `PRIVATE_RANGES_ONLY` Direct VPC egress so the same Job
reaches private-IP Cloud SQL without routing public Resend
traffic through the VPC. The Job deliberately reuses `api-database-url` and
`api-resend-api-key`, but its dedicated runtime identity can access only those
two secret containers. Production sets `scheduler_paused = false`; its safe
default remains `true` for new environments.

The frontend uses Direct VPC egress for private ranges and calls
`http://<api-private-hostname>`. It sends a Google-signed ID token in
`X-Serverless-Authorization`; the existing Living Vocabulary JWT remains in
`Authorization`. The token uses the API's explicit
`service_identity_audience`, which remains the original Cloud Run HTTPS origin
after the default `run.app` route is disabled. Route availability and token
audience are separate contracts. Cloudflare remains authoritative for public
`<frontend-hostname>` DNS. Google Cloud DNS serves only the VPC-visible
`<private-dns-domain>` private zone.

The internal load-balancer frontend intentionally uses HTTP. This private hop
relies on Google Cloud's network-layer authentication, integrity protection,
and encryption, while Cloud Run IAM authenticates API callers. See the
[`private-service-routing` decision](../infra/terraform/google/private-service-routing/README.md#http-frontend-decision)
for the HTTPS tradeoff and revisit triggers.

Review every plan before applying it. Use a versioned image tag for
`initial_image`; `latest` is rejected. The API requires enabled
`api-database-url` and `api-jwt-secret` versions before its first apply and an
explicit numeric `database_url_secret_version`. See the
[`google/secrets` runbook](../infra/terraform/google/secrets/README.md) for
optional integration secrets and rotation.

The routing apply adds frontend, MCP, and API serverless NEGs only after all
three services exist. The Cloudflare root creates public routes for frontend
and MCP only; it never publishes the private API hostname or Cloud SQL. It
advertises the Cloud SQL private address as a `/32` to enrolled WARP clients
and configures the default device profile in include mode with that same route.
The root reads Cloud SQL remote state, so apply `google/cloud-sql` before
planning it. Follow the tunnel runbook for singleton-profile state transfer,
connector-token bootstrap, private database validation, and production routing
operations.

## Configure reviewer sign-in

Reviewer sign-in is disabled by default. Enable it only for a dedicated account
with sample data, following the [plugin publication runbook](plugin-publication.md).

1. Release and verify the API and frontend images that support reviewer sign-in.
2. Apply `google/secrets` to create `api-reviewer-password-hash`. If the
   environment overrides `api_secret_ids`, include that container in the set.
   Generate a strong random password and enter it at the interactive prompt
   below with shell tracing disabled. Record the enabled numeric version
   returned by Secret Manager.

   ```sh
   (
     set -o pipefail
     reviewer_hash=$(htpasswd -nBC 12 reviewer | cut -d: -f2-) &&
       test -n "$reviewer_hash" &&
       printf '%s' "$reviewer_hash" |
       gcloud secrets versions add api-reviewer-password-hash --data-file=-
   )
   ```

3. In the ignored API tfvars, set `reviewer_login` with the dedicated account's
   `user_id` and the numeric `password_hash_secret_version` as strings. Check,
   plan, and apply `google/cloud-run-api`. Verify the resulting revision is ready
   and the plan grants secret access only to the API runtime identity.
4. Check, plan, and apply `google/cloud-run-frontend`. The frontend reads the
   API root's `reviewer_login_enabled` output and sets
   `REVIEWER_LOGIN_ENABLED=true` when enabled. Verify the public HTTPS
   reviewer sign-in and complete the OAuth and MCP tests in the publication
   runbook from outside the private network.

If the **Reviewer sign-in** link is missing during a ChatGPT connection, check
that the API root outputs `reviewer_login_enabled = true`, then confirm the
frontend root was applied afterward and the live frontend revision has
`REVIEWER_LOGIN_ENABLED=true`. Frontend Terraform treats older API state that
lacks the output as disabled. Remote state read errors still surface.

If the API logs `reviewer sign-in disabled` with reason
`invalid configuration`, check that the configured UUID is valid and nonzero.
Check that the pinned secret version is enabled and contains a bcrypt verifier
with cost 10–14. The command above uses cost 12.

For credential rotation, upload the replacement hash, update the API pin, and
apply the API root. Verify the replacement with a fresh browser session and
update the portal's private reviewer fields. To disable new reviewer sign-ins,
remove `reviewer_login` from the API tfvars, apply the API root, then apply the
frontend root to remove its flag. Disabling the entry point is separate from
revoking existing authorizations. Follow the publication runbook for account
retirement and keep the test account available for subsequent reviews.

## Temporary domain migration runbook

The one-time domain cutover procedure is maintained separately in
[`domain-migration.md`](domain-migration.md). Remove that temporary runbook and
this pointer after its cleanup criteria are satisfied.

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
both be green. Then validate the live service through the Cloudflare hostname:

```sh
curl --fail --show-error --silent --dump-header - \
  --output /dev/null "https://<frontend-hostname>/health"
```

The response should be HTTP 200 and include the released version in
`X-Phrasely-Version`. After origin lockdown, direct requests to each default
`run.app` URI must fail while the frontend and MCP Cloudflare paths remain
healthy. The API has no public diagnostic route.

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
the private load balancer, and the system does not expose a public diagnostic
route solely for that purpose.

For MCP, verify `/health`, both well-known OAuth discovery documents,
registration, authorization, token exchange, refresh, revocation, MCP
initialization, `tools/list`, authenticated collection tools, and the embedded
UI through `<mcp-hostname>`. Also confirm Cloudflare does not cache or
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
Scheduler state is enabled with schedule `30 8 * * *` and time zone
`Australia/Adelaide` (8:30 AM). Manual execution can send real email; follow the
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
   the `<api-private-hostname>` host route.

A Cloud Run 403 before the API logs a request usually means the
frontend runtime identity lacks `roles/run.invoker` or the ID-token audience is
wrong. A name-resolution or connection failure instead points to Direct VPC
egress, private DNS, or internal load-balancer routing.

## Roll back private frontend-to-API connectivity

Rollback does not require deleting the VPC or load balancer. Check out the last
known-good frontend Terraform revision, plan that frontend root against the
current state, and restore a previously recorded, reachable API target only if
an origin rollback actually requires it. Never set a deployed Cloud Run
frontend to the local-development value `http://127.0.0.1:8080`. A database-only
rollback changes the API's pinned `database_url_secret_version`; it does not
change frontend networking.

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
