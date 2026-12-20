# Terraform infrastructure

Living Vocabulary's Google Cloud and Cloudflare infrastructure is defined here with
Terraform. It includes Cloud Run services and deployment identities, the
private network and load balancer, Cloud SQL foundation, Cloudflare Tunnel and
production routing, and two [Cloudflare R2](https://developers.cloudflare.com/r2/)
buckets for phrase audio.

The public and private audio buckets stay separate so public landing-page audio
can never expose a user's private audio.

| Folder | What it creates |
| --- | --- |
| [`google/`](google/README.md) | Terraform setup for an existing Google Cloud project |
| [`google/artifact-registry/`](google/artifact-registry/README.md) | Docker registry and GitHub Actions keyless authentication |
| [`google/cloud-sql/`](google/cloud-sql/README.md) | Private PostgreSQL 18 instance, backups, and recovery foundation |
| [`cloudflare/r2-private-audio/`](cloudflare/r2-private-audio/README.md) | Private bucket for signed-in users' phrase audio |
| [`cloudflare/r2-public-audio/`](cloudflare/r2-public-audio/README.md) | Public bucket for landing-page audio on `assets.livingvocabulary.com` |
| [`cloudflare/tunnel/`](cloudflare/tunnel/README.md) | Cloudflare Tunnel, private frontend/MCP ingress, and least-privilege WARP route to Cloud SQL |
| [`cloudflare/public-routing/`](cloudflare/public-routing/README.md) | Production DNS routing through the tunnel |

Each Terraform root is managed on its own, with its own state, provider lock
file and README. Folders are grouped by provider. Start with `google/README.md`
for the Google Cloud setup and deployment order.

## Requirements

Terraform runs in Docker, so it does not need to be installed locally. Google
Cloud targets also require the Google Cloud CLI. See each provider README for
its setup requirements.

## Setup

```sh
cd infra/terraform
cp .env.example .env
```

Fill in `.env` with the Cloudflare account ID, zone ID and an API token. This
token only creates infrastructure; the app never uses it. Each folder's README
lists the token permissions it needs.

## Commands

Run from `infra/terraform/`, always naming the folder with `TF_TARGET`:

```sh
make init       TF_TARGET=cloudflare/r2-private-audio  # download the provider
make check      TF_TARGET=cloudflare/r2-private-audio  # format check and validate
make plan       TF_TARGET=cloudflare/r2-private-audio  # initialize, preview, and save the plan
make apply      TF_TARGET=cloudflare/r2-private-audio  # apply the saved plan
make auto-apply TF_TARGET=cloudflare/r2-private-audio  # create and immediately apply a fresh plan
make output     TF_TARGET=cloudflare/r2-private-audio  # print outputs
```

`make plan` runs `terraform init` first, so a separate initialization command
is optional. `make apply` applies the existing saved plan without asking again,
so read the whole `make plan` output first. `make auto-apply` does not pause for
review: it initializes the root, creates a fresh saved plan, and immediately
applies that exact plan. Use it only when an immediate apply is intentional.
Leaving out `TF_TARGET` stops with an error rather than guessing a folder.

## State

Each Terraform directory has its own state. The new `cloudflare/tunnel` and
`cloudflare/public-routing` roots use the same private Google Cloud Storage
state bucket as the Google roots, with separate prefixes configured in their
`backend.hcl` files. The existing Cloudflare audio roots continue to store
state locally; moving that state into the shared bucket is intentionally
deferred to a later PR.

Git ignores local state, `.env`, plan files, `.terraform/`, `backend.hcl`, and
`terraform.tfvars`. Never commit these files.

## Adding a folder

Create it under its provider (for example `cloudflare/<name>/`), add a short
README, and add the path to `TF_TARGETS` in the `Makefile`.
