# Phrase Digest on Cloud Run

Creates the one-shot `phrase-digest` Cloud Run Job, its dedicated runtime and
scheduler identities, and a paused Cloud Scheduler trigger. The job has no
serving URL, ingress, load balancer, or serverless NEG.

The runtime identity can read only `api-database-url` and
`api-resend-api-key`. Direct VPC egress through the application subnet lets the
same job reach private-IP Cloud SQL after the production database cutover while
public Resend traffic continues to use normal internet egress.

## Required image and secrets

Publish a versioned Phrase Digest image before applying this root. Do not use
`latest`. The existing backend release workflow publishes the worker as
`phrase-digest:<backend-version>`.

Both secret containers and enabled versions must exist before the first job
execution:

- `api-database-url`
- `api-resend-api-key`

The database secret continues to point at Railway until the separately
approved Cloud SQL cutover. Reusing it keeps the API and worker on the same
writable database throughout the migration.

## Configure and apply

From `infra/terraform/google`:

```sh
cp cloud-run-phrase-digest/backend.hcl.example cloud-run-phrase-digest/backend.hcl
cp cloud-run-phrase-digest/terraform.tfvars.example cloud-run-phrase-digest/terraform.tfvars
```

Set the state bucket, project, versioned image, deployer identity, sender, and
the cron expression currently configured in Railway. The Scheduler resource is
created paused even when the supplied schedule is valid.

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
invoker grant, and a paused Scheduler trigger. It must not create a Cloud Run
service, URL, load balancer, NEG, DNS record, or project-wide secret grant.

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
Resend, and updated `last_sent_at` values. Confirm the Scheduler remains paused
after validation. PR 6 owns enabling it.
