# Terraform infrastructure

Terraform runs through Docker Compose, so no local Terraform installation is
needed. Folders are grouped by provider, and each leaf folder is an independent
Terraform root with its own README, provider lock file and state.

| Root | Manages |
| --- | --- |
| [`cloudflare/r2-private-audio/`](cloudflare/r2-private-audio/README.md) | Private R2 bucket for Shuffle Listen audio |
| [`cloudflare/r2-public-audio/`](cloudflare/r2-public-audio/README.md) | Public R2 bucket for landing-page audio on `assets.getphrasely.com` |

## Setup

```sh
cd infra/terraform
cp .env.example .env
```

Replace the placeholders in `.env`. The Cloudflare API token manages
infrastructure only; it is never an R2 runtime credential. Each root's README
lists the token permissions it needs.

The `.env` file, Terraform state, plans and `.terraform/` directories are
ignored by Git.

## Commands

Run from `infra/terraform/`. `TF_TARGET` is required, so nothing runs against a
root by default:

```sh
make init   TF_TARGET=cloudflare/r2-private-audio
make check  TF_TARGET=cloudflare/r2-private-audio
make plan   TF_TARGET=cloudflare/r2-private-audio
make apply  TF_TARGET=cloudflare/r2-private-audio
make output TF_TARGET=cloudflare/r2-private-audio
```

`make plan` saves the plan inside the root (for example
`r2-private-audio.tfplan`), and `make apply` applies exactly that plan without
asking again. Review the full plan output before applying.

## State

State is local, in each root's `terraform.tfstate`. Back those files up: losing
one makes Terraform lose track of what it manages. A remote backend can be added
later without changing the Docker workflow.

## Adding a root

Create a folder under its provider (for example `cloudflare/<name>/`), add a
short README, and add the path to `TF_TARGETS` in the `Makefile`.
