# Google Cloud Terraform

This directory contains the Terraform code for Living Vocabulary on Google Cloud.
Each subdirectory manages one part of the infrastructure and has its own README.

| Folder | What it creates |
| --- | --- |
| [`foundation/`](foundation/README.md) | Organization folders and Google Cloud projects |
| [`artifact-registry/`](artifact-registry/README.md) | Docker repository and GitHub Actions Workload Identity Federation |
| [`secrets/`](secrets/README.md) | Secret Manager containers; values and versions remain outside Terraform |
| [`cloud-run-deployment/`](cloud-run-deployment/README.md) | Shared GitHub deployment identity for Cloud Run services |
| [`cloud-run-frontend/`](cloud-run-frontend/README.md) | Frontend Cloud Run service and runtime identity |
| [`cloud-run-api/`](cloud-run-api/README.md) | Private API Cloud Run service, runtime identity, and secret access |
| [`cloud-run-mcp/`](cloud-run-mcp/README.md) | Private MCP Cloud Run service, runtime identity, and API invocation grant |
| [`cloud-run-phrase-digest/`](cloud-run-phrase-digest/README.md) | One-shot Phrase Digest Cloud Run Job and Scheduler trigger |
| [`cloudflared-connector/`](cloudflared-connector/README.md) | Private outbound-only Cloudflare Tunnel connector VM and token version |
| [`private-networking/`](private-networking/README.md) | Shared VPC, regional subnets, private DNS, and Private Service Access |
| [`private-service-routing/`](private-service-routing/README.md) | Internal load balancer, API and MCP serverless NEGs, host routing, and API DNS record |
| [`cloud-sql/`](cloud-sql/README.md) | Private PostgreSQL 18 instance with backups and point-in-time recovery |

Terraform runs in Docker, so a local Terraform installation is not required.
Run the commands below from `infra/terraform`. Use `TF_TARGET` to choose which
directory Terraform should run in.

## Prerequisites

Install these manually:

- [Google Cloud CLI](https://cloud.google.com/sdk/docs/install)
- [Docker Compose](https://docs.docker.com/compose/install/)
- `make`

Sign in for the Google Cloud CLI and Terraform:

```sh
gcloud auth login
gcloud auth application-default login
```

## Bootstrap Google Cloud

The setup script prepares Google Cloud for Terraform. Before you run it, you
must already have a Google Cloud project linked to an existing, active billing
account. The script does not create a billing account or change the project's
billing association.

From `infra/terraform/google`:

```sh
cp env.example .env
```

Edit `.env` and set:

- The existing Google Cloud project ID
- The Google Cloud region
- A unique name for the Terraform state bucket

Use the project ID, not the project name or project number.

Run the setup script:

```sh
./setup.sh
```

The script shows the account, project, region, and bucket before it makes any
changes. Check these values carefully, then confirm. You can safely run the
script again if needed.

The script:

- Enables the Google Cloud APIs required by Terraform, including the Cloud
  Billing API used to read the project's existing billing association
- Creates a private bucket for Terraform state
- Enables object versioning and 30-day soft deletion on the bucket

The script does not create a project, connect a billing account, or create
service-account keys.

## Terraform workflow

The examples below use `google/foundation`. Change `TF_TARGET` when you want to
work with a different directory.

Initialize the module:

```sh
make init TF_TARGET=google/foundation
```

Check formatting and validate the configuration:

```sh
make check TF_TARGET=google/foundation
```

Create a plan:

```sh
make plan TF_TARGET=google/foundation
```

Review the plan output. If it is correct, apply it:

```sh
make apply TF_TARGET=google/foundation
```

Show the Terraform outputs:

```sh
make output TF_TARGET=google/foundation
```

## Destroying resources

There is no `make destroy` command. To destroy resources, run Terraform directly
and specify the target directory:

```sh
TF_TARGET=google/foundation docker compose run --rm terraform destroy
```

Check every resource in the destroy plan before you confirm it. Terraform cannot
delete resources that have deletion protection. You must disable that protection
first.

## Module documentation

Each directory explains what it creates and how to deploy it in its own README.
See [foundation/README.md](foundation/README.md) for the foundation.
