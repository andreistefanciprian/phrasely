# Phrase Digest on Cloud Run

Creates the one-shot `phrase-digest` Cloud Run Job, its dedicated runtime and
scheduler identities, and a Cloud Scheduler trigger. The variable defaults to
paused for safe provisioning; production enables the trigger at `30 8 * * *`
in `Australia/Adelaide` (8:30 AM).
The job has no
serving URL, ingress, load balancer, or serverless NEG.

Terraform sets `LOG_LEVEL=DEBUG` by default for execution diagnostics. Set
`log_level` to another validated level in environment-specific tfvars when less
verbose Cloud Logging is required.

Terraform also sets `BASE_URL` to the validated public frontend origin. The
worker uses that origin for every Phrase Digest link. Production uses
`https://livingvocabulary.com`; change it only through a reviewed Job plan.

The runtime identity can read only `api-database-url` and
`api-resend-api-key`. Direct VPC egress through the application subnet lets the
same job reaches private-IP Cloud SQL while
public Resend traffic continues to use normal internet egress.

## Required image and secrets

Publish a versioned Phrase Digest image before applying this root. Do not use
`latest`. The existing backend release workflow publishes the worker as
`phrase-digest:<backend-version>`.

Both secret containers and enabled versions must exist before the first job
execution:

- `api-database-url`
- `api-resend-api-key`

The database secret's latest enabled version points at Cloud SQL. The API pins
numeric version `3`; the Job resolves `latest` when an execution starts.

For future database-secret rotation, pause the Scheduler and do not execute the
Job after adding a version until the API rollout is verified and a deliberate
real-email execution is approved.

## Configure and apply

From `infra/terraform/google`:

```sh
cp cloud-run-phrase-digest/backend.hcl.example cloud-run-phrase-digest/backend.hcl
cp cloud-run-phrase-digest/terraform.tfvars.example cloud-run-phrase-digest/terraform.tfvars
```

Set the state bucket, project, versioned image, deployer identity, public
frontend origin, sender, and the intended cron expression. `base_url` must be
an HTTPS origin without a trailing slash or path. Production uses
`scheduler_paused = false` after a deliberate Cloud Run Job execution
succeeded. Keep the safe default `true` in new environments.

From `infra/terraform`:

```sh
make init  TF_TARGET=google/cloud-run-phrase-digest
make check TF_TARGET=google/cloud-run-phrase-digest
make plan  TF_TARGET=google/cloud-run-phrase-digest
make apply TF_TARGET=google/cloud-run-phrase-digest
make output TF_TARGET=google/cloud-run-phrase-digest
```

Review the saved plan before applying it. Confirm that it creates one Cloud Run
Job, two dedicated service accounts, exact secret-level grants, a job-level
invoker grant, the intended Scheduler state, and the reviewed `BASE_URL`. It
must not create a Cloud Run service, URL, load balancer, NEG, DNS record, or
project-wide secret grant. To roll back a frontend-origin change, restore the
previous `base_url`, review the resulting Job-template-only plan, and apply this
root; no image, IAM, ingress, secret, or network change is required.

## Configure GitHub Actions

After applying the root, configure the job name used by the deployment
workflow:

```sh
gh variable set GCP_PHRASE_DIGEST_CLOUD_RUN_JOB --body "phrase-digest"
```

The existing Google Cloud, Workload Identity, deployer service account, and
Artifact Registry variables are reused. Do not run the deployment workflow
before Terraform creates the job and grants the deployer permission to use the
dedicated runtime identity.

## Manual execution

An execution can send real email to every opted-in user who is due. Confirm the
database target, Resend credential, sender, and intended recipients before
running:

```sh
gcloud run jobs execute phrase-digest \
  --project="$GCP_PROJECT_ID" \
  --region="australia-southeast1" \
  --wait
```

Then inspect the execution and structured logs:

```sh
gcloud run jobs executions list \
  --job=phrase-digest \
  --project="$GCP_PROJECT_ID" \
  --region="australia-southeast1"

gcloud logging read \
  'resource.type="cloud_run_job" AND resource.labels.job_name="phrase-digest"' \
  --project="$GCP_PROJECT_ID" \
  --limit=100
```

Require a successful execution, `phrase digest sent` log entries for delivered
messages, no database or secret-access errors, matching accepted sends in
Resend, and updated `last_sent_at` values. For any future deliberate execution,
pause the Scheduler first and restore its reviewed state afterward. Production
uses `scheduler_paused = false`; confirm the Scheduler is enabled and the
Job execution and delivery state are healthy after the operation.
